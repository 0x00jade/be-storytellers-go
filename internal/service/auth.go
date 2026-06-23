// Package service contains application use cases. Services compose repositories
// and external clients (Redis, S3) and never depend on HTTP transport.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const googleUserInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

// AuthService implements the OAuth-style login + JWT issuance flow.
type AuthService struct {
	users       repository.UserRepository
	jwt         *auth.JWT
	rdb         *redis.Client
	http        *http.Client
	accessTTL   time.Duration
	refreshTTL  time.Duration
}

// NewAuthService constructs an AuthService.
func NewAuthService(users repository.UserRepository, jwtUtil *auth.JWT, rdb *redis.Client, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{
		users:      users,
		jwt:        jwtUtil,
		rdb:        rdb,
		http:       &http.Client{Timeout: 10 * time.Second},
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
}

// VerifyGoogleToken exchanges a Google access token for our app tokens.
func (s *AuthService) VerifyGoogleToken(ctx context.Context, googleAccessToken string) (*dto.TokenResponse, error) {
	info, err := s.fetchGoogleUserInfo(ctx, googleAccessToken)
	if err != nil {
		return nil, err
	}
	if !info.EmailVerified {
		return nil, apperr.Unauthorized("Google email not verified")
	}
	user, err := s.findOrCreateUser(ctx, info)
	if err != nil {
		return nil, err
	}
	if !user.Active {
		return nil, apperr.Unauthorized("Account is inactive")
	}
	return s.issueTokens(ctx, user)
}

func (s *AuthService) fetchGoogleUserInfo(ctx context.Context, token string) (*googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build google request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, apperr.Unauthorized("Failed to verify Google token")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, apperr.Unauthorized("Invalid Google access token")
	}
	info := &googleUserInfo{}
	if err := json.NewDecoder(resp.Body).Decode(info); err != nil {
		return nil, apperr.Unauthorized("Invalid Google response")
	}
	return info, nil
}

func (s *AuthService) findOrCreateUser(ctx context.Context, info *googleUserInfo) (*models.User, error) {
	u, err := s.users.FindByEmail(ctx, info.Email)
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find user: %w", err)
	}
	username, err := s.generateUniqueUsername(ctx, info.Name)
	if err != nil {
		return nil, err
	}
	displayName := info.Name
	avatar := info.Picture
	return s.users.Create(ctx, &models.User{
		Email:       info.Email,
		Username:    username,
		DisplayName: nullableString(displayName),
		AvatarURL:   nullableString(avatar),
		Provider:    "GOOGLE",
		ProviderID:  info.Sub,
	})
}

func (s *AuthService) generateUniqueUsername(ctx context.Context, displayName string) (string, error) {
	base := normalizeUsernameBase(displayName)
	for i := 0; i < 20; i++ {
		candidate := fmt.Sprintf("%s%d", base, rand.Intn(9000)+1000)
		exists, err := s.users.ExistsByUsername(ctx, candidate)
		if err != nil {
			return "", fmt.Errorf("check username: %w", err)
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", apperr.Internal("Could not generate unique username")
}

func normalizeUsernameBase(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return "user"
	}
	return string(out)
}

func (s *AuthService) issueTokens(ctx context.Context, user *models.User) (*dto.TokenResponse, error) {
	access, err := s.jwt.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}
	refresh := s.jwt.GenerateRefreshToken()
	if err := s.storeSession(ctx, user.ID, refresh); err != nil {
		return nil, err
	}
	return &dto.TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, nil
}

func (s *AuthService) storeSession(ctx context.Context, userID uuid.UUID, refresh string) error {
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, sessionKey(userID), refresh, s.refreshTTL)
	pipe.Set(ctx, refreshKey(refresh), userID.String(), s.refreshTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// Refresh trades a valid refresh token for new access + refresh tokens.
func (s *AuthService) Refresh(ctx context.Context, providedRefresh string) (*dto.TokenResponse, error) {
	userIDStr, err := s.rdb.Get(ctx, refreshKey(providedRefresh)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, apperr.Unauthorized("Session expired")
	}
	if err != nil {
		return nil, fmt.Errorf("get refresh: %w", err)
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, apperr.Unauthorized("Invalid session")
	}
	stored, err := s.rdb.Get(ctx, sessionKey(userID)).Result()
	if err != nil || stored != providedRefresh {
		return nil, apperr.Unauthorized("Invalid refresh token")
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil || !user.Active {
		return nil, apperr.Unauthorized("User not found or inactive")
	}

	// Rotate: delete old, issue new.
	pipe := s.rdb.TxPipeline()
	pipe.Del(ctx, refreshKey(providedRefresh))
	pipe.Del(ctx, sessionKey(userID))
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, fmt.Errorf("rotate session: %w", err)
	}
	return s.issueTokens(ctx, user)
}

// Logout blacklists the access-token JTI and clears the user session.
func (s *AuthService) Logout(ctx context.Context, jti string, userID uuid.UUID, tokenExpiry time.Time) error {
	ttl := time.Until(tokenExpiry)
	if ttl > 0 {
		if err := s.rdb.Set(ctx, "jwt:blacklist:"+jti, "true", ttl).Err(); err != nil {
			return fmt.Errorf("blacklist jti: %w", err)
		}
	}
	if refresh, err := s.rdb.Get(ctx, sessionKey(userID)).Result(); err == nil {
		_ = s.rdb.Del(ctx, refreshKey(refresh)).Err()
	}
	_ = s.rdb.Del(ctx, sessionKey(userID)).Err()
	return nil
}

// GetMe returns the profile for the authenticated user.
func (s *AuthService) GetMe(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Unauthorized("User not found")
	}
	if err != nil {
		return nil, err
	}
	return &dto.UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		Bio:         user.Bio,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339Nano),
	}, nil
}

func sessionKey(id uuid.UUID) string { return "session:" + id.String() }
func refreshKey(rt string) string    { return "rt:" + rt }

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

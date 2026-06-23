// Package main is the HTTP server entrypoint for the storytellers backend.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/demo/be-storytellers-go/config"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/cache"
	"github.com/demo/be-storytellers-go/internal/db"
	"github.com/demo/be-storytellers-go/internal/handler"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/demo/be-storytellers-go/internal/router"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/demo/be-storytellers-go/internal/storage"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.Database.URL)
	if err != nil {
		logger.Error("db init failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	rdb, err := cache.NewClient(ctx, cfg.Redis.Addr(), cfg.Redis.Password)
	if err != nil {
		logger.Error("redis init failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = rdb.Close() }()

	s3, err := storage.NewS3(ctx, cfg.AWS.Region, cfg.AWS.S3Bucket)
	if err != nil {
		// S3 is optional for local development; log and continue.
		logger.Warn("s3 init failed; uploads will be unavailable", "err", err)
		s3 = nil
	}

	jwtUtil := auth.NewJWT(cfg.JWT.Secret, cfg.JWT.AccessTokenExpiry)

	// Repositories
	users := repository.NewUserRepository(pool)
	follows := repository.NewFollowRepository(pool)
	stories := repository.NewStoryRepository(pool)
	tags := repository.NewTagRepository(pool)
	chapters := repository.NewChapterRepository(pool)
	comments := repository.NewCommentRepository(pool)
	reading := repository.NewReadingRepository(pool)
	notifs := repository.NewNotificationRepository(pool)

	// Services
	authSvc := service.NewAuthService(users, jwtUtil, rdb, cfg.JWT.AccessTokenExpiry, cfg.JWT.RefreshTokenExpiry)
	userSvc := service.NewUserService(users, follows, s3)
	storySvc := service.NewStoryService(stories, tags, users, follows, s3)
	tagSvc := service.NewTagService(tags)
	chapterSvc := service.NewChapterService(chapters, stories)
	commentSvc := service.NewCommentService(comments, chapters, stories, users)
	readingSvc := service.NewReadingService(reading, stories, chapters)
	notifSvc := service.NewNotificationService(notifs)
	searchSvc := service.NewSearchService(stories, tags, users, follows)
	uploadSvc := service.NewUploadService(s3)

	// Handlers
	hs := router.Handlers{
		Auth:         handler.NewAuthHandler(authSvc, jwtUtil),
		User:         handler.NewUserHandler(userSvc),
		Story:        handler.NewStoryHandler(storySvc),
		Tag:          handler.NewTagHandler(tagSvc),
		Chapter:      handler.NewChapterHandler(chapterSvc),
		Comment:      handler.NewCommentHandler(commentSvc),
		Reading:      handler.NewReadingHandler(readingSvc),
		Notification: handler.NewNotificationHandler(notifSvc),
		Search:       handler.NewSearchHandler(searchSvc),
		Upload:       handler.NewUploadHandler(uploadSvc),
	}

	engine := router.New(cfg, jwtUtil, rdb, hs)

	srv := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			cancel()
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-sig:
		logger.Info("shutdown signal received")
	case <-ctx.Done():
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
}

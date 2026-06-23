// Package router wires HTTP routes onto a Gin engine, mirroring the Spring
// service's URL contract under /api/v1.
package router

import (
	"github.com/demo/be-storytellers-go/config"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/handler"
	"github.com/demo/be-storytellers-go/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Handlers groups all the HTTP handlers the router needs to mount.
type Handlers struct {
	Auth         *handler.AuthHandler
	User         *handler.UserHandler
	Story        *handler.StoryHandler
	Tag          *handler.TagHandler
	Chapter      *handler.ChapterHandler
	Comment      *handler.CommentHandler
	Reading      *handler.ReadingHandler
	Notification *handler.NotificationHandler
	Search       *handler.SearchHandler
	Upload       *handler.UploadHandler
}

// New returns a fully configured Gin engine with all routes mounted.
func New(cfg config.Config, jwtUtil *auth.JWT, rdb *redis.Client, h Handlers) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORS.AllowedOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
	r.Use(middleware.Auth(jwtUtil, rdb))

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "UP"}) })

	v1 := r.Group("/api/v1")

	// Auth
	a := v1.Group("/auth")
	a.POST("/verify-token", h.Auth.VerifyGoogleToken)
	a.POST("/refresh", h.Auth.Refresh)
	a.POST("/logout", middleware.RequireAuth(), h.Auth.Logout)
	a.GET("/me", middleware.RequireAuth(), h.Auth.Me)

	// Users
	u := v1.Group("/users")
	u.GET("/me", middleware.RequireAuth(), h.User.Me)
	u.PATCH("/me", middleware.RequireAuth(), h.User.UpdateProfile)
	u.POST("/me/avatar", middleware.RequireAuth(), h.User.UploadAvatar)
	u.GET("/me/feed", middleware.RequireAuth(), h.Story.Feed)
	u.GET("/:username", h.User.GetProfile)
	u.POST("/:username/follow", middleware.RequireAuth(), h.User.Follow)
	u.DELETE("/:username/follow", middleware.RequireAuth(), h.User.Unfollow)
	u.GET("/:username/stories", h.Story.AuthorStories)

	// Stories + chapters + chapter comments
	s := v1.Group("/stories")
	s.GET("", h.Story.Browse)
	s.POST("", middleware.RequireAuth(), h.Story.Create)
	s.GET("/:slug", h.Story.GetBySlug)
	s.PATCH("/:slug", middleware.RequireAuth(), h.Story.Update)
	s.DELETE("/:slug", middleware.RequireAuth(), h.Story.Delete)
	s.POST("/:slug/cover", middleware.RequireAuth(), h.Story.UploadCover)
	s.PATCH("/:slug/cover", middleware.RequireAuth(), h.Story.UpdateCover)
	s.PUT("/:slug/tags", middleware.RequireAuth(), h.Story.ReplaceTags)

	s.GET("/:slug/chapters", h.Chapter.List)
	s.POST("/:slug/chapters", middleware.RequireAuth(), h.Chapter.Create)
	s.GET("/:slug/chapters/:number", h.Chapter.Read)
	s.PATCH("/:slug/chapters/:number", middleware.RequireAuth(), h.Chapter.Update)
	s.DELETE("/:slug/chapters/:number", middleware.RequireAuth(), h.Chapter.Delete)
	s.POST("/:slug/chapters/:number/publish", middleware.RequireAuth(), h.Chapter.Publish)
	s.POST("/:slug/chapters/:number/autosave", middleware.RequireAuth(), h.Chapter.Autosave)
	s.PUT("/:slug/chapters/:number/content", middleware.RequireAuth(), h.Chapter.SaveContent)
	s.GET("/:slug/chapters/:number/versions", middleware.RequireAuth(), h.Chapter.ListVersions)
	s.GET("/:slug/chapters/:number/versions/:versionNumber", middleware.RequireAuth(), h.Chapter.GetVersion)

	s.GET("/:slug/chapters/:number/comments", h.Comment.ListTopLevel)
	s.POST("/:slug/chapters/:number/comments", middleware.RequireAuth(), h.Comment.Create)

	// Comments (top-level + replies + votes)
	c := v1.Group("/comments")
	c.GET("/:id/replies", h.Comment.ListReplies)
	c.PATCH("/:id", middleware.RequireAuth(), h.Comment.Update)
	c.DELETE("/:id", middleware.RequireAuth(), h.Comment.Delete)
	c.POST("/:id/vote", middleware.RequireAuth(), h.Comment.Vote)

	// Tags + search
	v1.GET("/tags", h.Tag.List)
	v1.GET("/search/tags", h.Tag.Search)
	v1.GET("/search/stories", h.Search.Stories)
	v1.GET("/search/users", h.Search.Users)

	// "Me" namespace: library + progress + notifications
	me := v1.Group("/me", middleware.RequireAuth())
	me.GET("/library", h.Reading.GetLists)
	me.POST("/library", h.Reading.CreateList)
	me.POST("/library/:listId/stories/:storyId", h.Reading.AddToList)
	me.DELETE("/library/:listId/stories/:storyId", h.Reading.RemoveFromList)
	me.PUT("/reading-progress/:storyId", h.Reading.UpsertProgress)
	me.GET("/reading-history", h.Reading.History)
	me.GET("/notifications", h.Notification.List)
	me.PATCH("/notifications/read", h.Notification.MarkAllRead)
	me.PATCH("/notifications/:id/read", h.Notification.MarkOneRead)

	// Uploads
	v1.POST("/upload/presign", middleware.RequireAuth(), h.Upload.Presign)

	return r
}

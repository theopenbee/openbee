package routes

import (
	"github.com/gin-gonic/gin"
)

func (s *Server) registerAuthRoutes() {
	authGroup := s.router.Group("/api/auth")
	authGroup.POST("/login", s.Auth.Login)
	authGroup.POST("/refresh", s.Auth.Refresh)
}

func (s *Server) registerAPIRoutes(r *gin.RouterGroup) {
	// Current-user endpoints
	r.GET("/me", s.Auth.Me)
	r.POST("/me/password", s.Auth.ChangePassword)
	r.GET("/version", s.Version.Get)

	// Workers
	r.POST("/workers", s.Workers.Create)
	r.GET("/workers", s.Workers.List)
	r.GET("/workers/random-name", s.Workers.RandomName)
	r.GET("/workers/:id", s.Workers.Get)
	r.PUT("/workers/:id", s.Workers.Update)
	r.DELETE("/workers/:id", s.Workers.Delete)
	r.GET("/engines/:id/models", s.Workers.EngineModels)
	r.GET("/avatars", s.Avatars.List)
	r.GET("/avatars/:plugin/:name", s.Avatars.Image)

	r.GET("/workers/:id/tasks", s.Executions.WorkerTasks)
	r.GET("/executions/:id", s.Executions.Get)

	// Local chat & messages
	r.GET("/local/conversations", s.LocalChat.ListConversations)
	r.GET("/local/conversations/:cid/messages", s.LocalChat.GetMessages)
	r.POST("/local/conversations/:cid/messages", s.LocalChat.SendMessage)
	r.POST("/local/conversations/:cid/messages/:mid/choice", s.LocalChat.ChooseButton)
	r.POST("/local/conversations/:cid/messages/:mid/blocks/:bid/check", s.LocalChat.CheckItem)
	r.POST("/local/conversations/:cid/messages/:mid/blocks/:bid/submit", s.LocalChat.SubmitForm)
	r.POST("/local/conversations/:cid/read", s.LocalChat.MarkRead)
	r.POST("/local/conversations/:cid/clear", s.LocalChat.Clear)
	r.POST("/local/conversations/:cid/stop", s.LocalChat.Stop)
	r.POST("/local/media", s.LocalChat.UploadMedia)
	r.GET("/local/media/:filename", s.LocalChat.ServeMedia)
	r.GET("/local/stream", s.LocalChat.StreamReplies)

	// Env
	r.GET("/envs", s.Envs.List)
	r.POST("/envs", s.Envs.Create)
	r.PUT("/envs/:id", s.Envs.Update)
	r.DELETE("/envs/:id", s.Envs.Delete)

	// System configs
	r.GET("/system-configs", s.SystemConfigs.Get)
	r.PUT("/system-configs/:key", s.SystemConfigs.Set)

	r.GET("/storage/usage", s.Storage.Usage)
	r.GET("/storage/cleanup", s.Storage.GetCleanup)
	r.PUT("/storage/cleanup", s.Storage.SetCleanup)
	r.POST("/storage/cleanup/run", s.Storage.RunCleanup)

	r.GET("/onboarding", s.Onboarding.Get)
	r.POST("/onboarding/skip", s.Onboarding.Skip)
}

func (s *Server) registerPluginRoutes(r *gin.RouterGroup) {
	r.GET("", s.Plugins.List)
	r.GET("/catalog", s.Plugins.Catalog)
	r.POST("/install", s.Plugins.Install)
	r.GET("/operations", s.Plugins.Operations)
	r.GET("/operations/:id", s.Plugins.Operation)
	r.GET("/:id", s.Plugins.Get)
	r.PUT("/:id/settings", s.Plugins.UpdateSettings)
	r.POST("/:id/enable", s.Plugins.Enable)
	r.POST("/:id/disable", s.Plugins.Disable)
	r.POST("/:id/restart", s.Plugins.Restart)
	r.DELETE("/:id", s.Plugins.Uninstall)
	r.POST("/:id/setup", s.Plugins.StartSetup)
	r.GET("/setup/:sid/events", s.Plugins.SetupEvents)
	r.POST("/setup/:sid/input", s.Plugins.SetupInput)
	r.DELETE("/setup/:sid", s.Plugins.CancelSetup)
}

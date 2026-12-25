package server

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/ai-lms/internal/config"
	"github.com/yourorg/ai-lms/internal/handler"
	"github.com/yourorg/ai-lms/internal/middleware"
)

type Server struct {
	engine *gin.Engine
	cfg    *config.Config
	authH  *handler.AuthHandler
	courseH *handler.CourseHandler
	aiH    *handler.AIHandler
}

func New(cfg *config.Config, authH *handler.AuthHandler, courseH *handler.CourseHandler, aiH *handler.AIHandler) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.RequestID())

	s := &Server{engine: r, cfg: cfg, authH: authH, courseH: courseH, aiH: aiH}
	s.registerRoutes()
	return s
}

func (s *Server) Engine() *gin.Engine { return s.engine }

func (s *Server) registerRoutes() {
	v1 := s.engine.Group("/api/v1")

	// Public auth
	auth := v1.Group("/auth")
	{
		auth.POST("/register", s.authH.Register)
		auth.POST("/login", s.authH.Login)
		auth.POST("/refresh", s.authH.Refresh)
	}

	// Course browsing (public)
	v1.GET("/courses", s.courseH.List)
	v1.GET("/courses/:id", s.courseH.Get)

	// Authenticated routes
	authn := v1.Group("")
	authn.Use(middleware.Auth(s.cfg.JWTSecret))
	{
		// Instructor/admin course management
		authn.POST("/courses", middleware.RequireRole("instructor", "admin", "super_admin"), s.courseH.Create)
		authn.POST("/courses/:id/submit-review", middleware.RequireRole("instructor"), s.courseH.SubmitReview)
		authn.POST("/courses/:id/publish", middleware.RequireRole("admin", "super_admin"), s.courseH.Publish)

		// AI
		authn.POST("/ai/tutor/chat", s.aiH.TutorChat)
	}
}
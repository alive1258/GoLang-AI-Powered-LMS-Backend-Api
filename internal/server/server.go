package server

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yourorg/ai-lms/internal/config"
	"github.com/yourorg/ai-lms/internal/handler"
	"github.com/yourorg/ai-lms/internal/middleware"
	"github.com/yourorg/ai-lms/internal/observability"
	"github.com/yourorg/ai-lms/internal/ws"
)

type Server struct {
	engine     *gin.Engine
	cfg        *config.Config
	authH      *handler.AuthHandler
	courseH    *handler.CourseHandler
	enrollH    *handler.EnrollmentHandler
	assessH    *handler.AssessmentHandler
	paymentH   *handler.PaymentHandler
	notifH     *handler.NotificationHandler
	aiH        *handler.AIHandler
	wsHub      *ws.Hub
	rdb        *redis.Client
}

type Dependencies struct {
	Cfg      *config.Config
	RDB      *redis.Client
	AuthH    *handler.AuthHandler
	CourseH  *handler.CourseHandler
	EnrollH  *handler.EnrollmentHandler
	AssessH  *handler.AssessmentHandler
	PaymentH *handler.PaymentHandler
	NotifH   *handler.NotificationHandler
	AIH      *handler.AIHandler
	WSHub    *ws.Hub
}

func New(d Dependencies) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.Use(gin.Recovery(), middleware.RequestID(), middleware.CORS(d.Cfg.CORSOrigins))
	r.Use(observability.MetricsMiddleware())

	rl := middleware.NewRateLimiter(d.RDB, 120, time.Minute, "rl:api")
	r.Use(rl.Middleware(middleware.IPKey))

	r.GET("/metrics", observability.MetricsHandler())

	s := &Server{
		engine: r, cfg: d.Cfg,
		authH: d.AuthH, courseH: d.CourseH, enrollH: d.EnrollH,
		assessH: d.AssessH, paymentH: d.PaymentH, notifH: d.NotifH,
		aiH: d.AIH, wsHub: d.WSHub, rdb: d.RDB,
	}
	s.registerRoutes()
	return s
}

func (s *Server) Engine() *gin.Engine { return s.engine }

func (s *Server) registerRoutes() {
	v1 := s.engine.Group("/api/v1")

	// Public
	auth := v1.Group("/auth")
	auth.POST("/register", s.authH.Register)
	auth.POST("/login", s.authH.Login)
	auth.POST("/refresh", s.authH.Refresh)

	v1.GET("/courses", s.courseH.List)
	v1.GET("/courses/:id", s.courseH.Get)
	v1.POST("/payments/webhooks/:provider", s.paymentH.Webhook)

	// Authenticated
	authn := v1.Group("")
	authn.Use(middleware.Auth(s.cfg.JWTSecret))
	{
		// Courses
		authn.POST("/courses", middleware.RequireRole("instructor", "admin", "super_admin"), s.courseH.Create)
		authn.POST("/courses/:id/submit-review", middleware.RequireRole("instructor"), s.courseH.SubmitReview)
		authn.POST("/courses/:id/publish", middleware.RequireRole("admin", "super_admin"), s.courseH.Publish)

		// Enrollment
		authn.POST("/courses/:id/enroll", s.enrollH.Enroll)
		authn.GET("/enrollments", s.enrollH.List)
		authn.POST("/enrollments/:id/cancel", s.enrollH.Cancel)
		authn.POST("/lessons/:id/complete", s.enrollH.CompleteLesson)

		// Assessments
		authn.POST("/courses/:id/assignments", middleware.RequireRole("instructor", "admin"), s.assessH.CreateAssignment)
		authn.POST("/assignments/:id/submissions", s.assessH.SubmitAssignment)
		authn.POST("/courses/:id/quizzes", middleware.RequireRole("instructor", "admin"), s.assessH.CreateQuiz)
		authn.POST("/quizzes/:id/questions", middleware.RequireRole("instructor", "admin"), s.assessH.AddQuestion)
		authn.POST("/quizzes/:id/start", s.assessH.StartQuiz)
		authn.POST("/attempts/:id/submit", s.assessH.SubmitQuiz)

		// Payments
		authn.POST("/payments/checkout", s.paymentH.Checkout)

		// Notifications
		authn.GET("/notifications", s.notifH.List)
		authn.POST("/notifications/:id/read", s.notifH.MarkRead)

		// AI
		authn.POST("/ai/tutor/chat", s.aiH.TutorChat)
		authn.POST("/ai/knowledge/documents", s.aiH.UploadDocument)

		// WebSocket
		authn.GET("/ws", s.wsHub.HandleWS)
	}
}
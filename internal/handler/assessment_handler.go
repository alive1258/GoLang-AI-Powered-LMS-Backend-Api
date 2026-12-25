package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/pkg/response"
	"github.com/yourorg/ai-lms/internal/service"
)

type AssessmentHandler struct {
	svc *service.AssessmentService
}

func NewAssessmentHandler(svc *service.AssessmentService) *AssessmentHandler {
	return &AssessmentHandler{svc: svc}
}

type createAssignmentReq struct {
	Title        string     `json:"title" binding:"required"`
	Instructions string     `json:"instructions"`
	DueAt        *time.Time `json:"due_at"`
}

func (h *AssessmentHandler) CreateAssignment(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	var req createAssignmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	a, err := h.svc.CreateAssignment(c.Request.Context(), courseID, req.Title, req.Instructions, req.DueAt)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, a)
}

type submitAssignmentReq struct {
	Content string `json:"content"`
	FileURL string `json:"file_url"`
}

func (h *AssessmentHandler) SubmitAssignment(c *gin.Context) {
	assignmentID, _ := uuid.Parse(c.Param("id"))
	uid := c.MustGet("user_id").(uuid.UUID)
	var req submitAssignmentReq
	_ = c.ShouldBindJSON(&req)
	if err := h.svc.SubmitAssignment(c.Request.Context(), assignmentID, uid, req.Content, req.FileURL); err != nil {
		response.Error(c, http.StatusBadRequest, "submit_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, gin.H{"message": "submitted"})
}

type createQuizReq struct {
	Title        string  `json:"title" binding:"required"`
	TimeLimitMin int     `json:"time_limit_min"`
	PassScore    float64 `json:"pass_score"`
}

func (h *AssessmentHandler) CreateQuiz(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	var req createQuizReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	q, err := h.svc.CreateQuiz(c.Request.Context(), courseID, req.Title, req.TimeLimitMin, req.PassScore)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, q)
}

type addQuestionReq struct {
	Type    string   `json:"type" binding:"required"`
	Prompt  string   `json:"prompt" binding:"required"`
	Options []string `json:"options"`
	Answer  string   `json:"answer" binding:"required"`
	Points  float64  `json:"points"`
}

func (h *AssessmentHandler) AddQuestion(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	var req addQuestionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if req.Points == 0 {
		req.Points = 1
	}
	q, err := h.svc.AddQuestion(c.Request.Context(), quizID, req.Type, req.Prompt, req.Options, req.Answer, req.Points)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, q)
}

func (h *AssessmentHandler) StartQuiz(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	uid := c.MustGet("user_id").(uuid.UUID)
	attempt, err := h.svc.StartQuiz(c.Request.Context(), quizID, uid)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "start_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, attempt)
}

type submitQuizReq struct {
	Answers []service.AnswerInput `json:"answers" binding:"required"`
}

func (h *AssessmentHandler) SubmitQuiz(c *gin.Context) {
	attemptID, _ := uuid.Parse(c.Param("id"))
	var req submitQuizReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	score, err := h.svc.SubmitQuiz(c.Request.Context(), attemptID, req.Answers)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "submit_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"score": score})
}
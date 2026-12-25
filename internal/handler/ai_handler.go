package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/ai/provider"
	"github.com/yourorg/ai-lms/internal/ai/rag"
	"github.com/yourorg/ai-lms/internal/pkg/response"
)

type AIHandler struct {
	tutor *rag.Tutor
}

func NewAIHandler(tutor *rag.Tutor) *AIHandler { return &AIHandler{tutor: tutor} }

type tutorChatReq struct {
	CourseID uuid.UUID              `json:"course_id" binding:"required"`
	Question string                 `json:"question" binding:"required"`
	History  []provider.ChatMessage `json:"history"`
}

func (h *AIHandler) TutorChat(c *gin.Context) {
	var req tutorChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	ans, err := h.tutor.Ask(c.Request.Context(), req.CourseID, req.History, req.Question)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "ai_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, ans)
}
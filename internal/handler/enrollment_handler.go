package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"github.com/yourorg/ai-lms/internal/pkg/response"
	"github.com/yourorg/ai-lms/internal/service"
)

type EnrollmentHandler struct {
	svc *service.EnrollmentService
}

func NewEnrollmentHandler(svc *service.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{svc: svc}
}

func (h *EnrollmentHandler) Enroll(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_id", "invalid course id")
		return
	}
	uid := c.MustGet("user_id").(uuid.UUID)
	e, err := h.svc.Enroll(c.Request.Context(), uid, courseID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "enroll_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, e)
}

func (h *EnrollmentHandler) List(c *gin.Context) {
	uid := c.MustGet("user_id").(uuid.UUID)
	p := pagination.FromContext(c)
	items, total, err := h.svc.ListByUser(c.Request.Context(), uid, p)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{
		"items": items,
		"meta":  gin.H{"page": p.Page, "page_size": p.PageSize, "total": total},
	})
}

func (h *EnrollmentHandler) Cancel(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	uid := c.MustGet("user_id").(uuid.UUID)
	if err := h.svc.Cancel(c.Request.Context(), id, uid); err != nil {
		response.Error(c, http.StatusBadRequest, "cancel_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "cancelled"})
}

func (h *EnrollmentHandler) CompleteLesson(c *gin.Context) {
	lessonID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_id", "invalid lesson id")
		return
	}
	uid := c.MustGet("user_id").(uuid.UUID)
	if err := h.svc.MarkLessonComplete(c.Request.Context(), uid, lessonID); err != nil {
		response.Error(c, http.StatusBadRequest, "complete_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "lesson completed"})
}
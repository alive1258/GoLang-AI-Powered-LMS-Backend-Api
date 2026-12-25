package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"github.com/yourorg/ai-lms/internal/pkg/response"
	"github.com/yourorg/ai-lms/internal/service"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

func (h *NotificationHandler) List(c *gin.Context) {
	uid := c.MustGet("user_id").(uuid.UUID)
	p := pagination.FromContext(c)
	items, total, err := h.svc.List(c.Request.Context(), uid, p)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{
		"items": items,
		"meta":  gin.H{"page": p.Page, "page_size": p.PageSize, "total": total},
	})
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	uid := c.MustGet("user_id").(uuid.UUID)
	if err := h.svc.MarkRead(c.Request.Context(), id, uid); err != nil {
		response.Error(c, http.StatusBadRequest, "mark_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"read": true})
}
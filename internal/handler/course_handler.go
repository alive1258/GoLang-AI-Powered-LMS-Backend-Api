package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/ai-lms/internal/pkg/pagination"
	"github.com/yourorg/ai-lms/internal/pkg/response"
	"github.com/yourorg/ai-lms/internal/service"
)

type CourseHandler struct {
	svc *service.CourseService
}

func NewCourseHandler(svc *service.CourseService) *CourseHandler {
	return &CourseHandler{svc: svc}
}

func (h *CourseHandler) Create(c *gin.Context) {
	var in service.CreateCourseInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	uid := c.MustGet("user_id").(uuid.UUID)
	course, err := h.svc.Create(c.Request.Context(), uid, in)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, course)
}

func (h *CourseHandler) List(c *gin.Context) {
	p := pagination.FromContext(c)
	courses, total, err := h.svc.ListPublished(c.Request.Context(), p)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{
		"items": courses,
		"meta":  gin.H{"page": p.Page, "page_size": p.PageSize, "total": total},
	})
}

func (h *CourseHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_id", "invalid course id")
		return
	}
	course, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", "course not found")
		return
	}
	response.Success(c, http.StatusOK, course)
}

func (h *CourseHandler) SubmitReview(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	uid := c.MustGet("user_id").(uuid.UUID)
	if err := h.svc.SubmitForReview(c.Request.Context(), id, uid); err != nil {
		response.Error(c, http.StatusBadRequest, "submit_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "submitted for review"})
}

func (h *CourseHandler) Publish(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	role := c.MustGet("role").(string)
	if err := h.svc.Publish(c.Request.Context(), id, role); err != nil {
		response.Error(c, http.StatusForbidden, "publish_failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "published"})
}
// --- appended to AIHandler ---

type documentUploadReq struct {
	CourseID uuid.UUID `json:"course_id" binding:"required"`
	LessonID *uuid.UUID `json:"lesson_id"`
	Title    string    `json:"title" binding:"required"`
	Content  string    `json:"content" binding:"required"`
}

func (h *AIHandler) UploadDocument(c *gin.Context) {
	var req documentUploadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	// create AIDocument record
	doc := &domain.AIDocument{
		CourseID:  req.CourseID,
		LessonID:  req.LessonID,
		Title:     req.Title,
		Status:    "pending",
	}
	if err := h.db.WithContext(c.Request.Context()).Create(doc).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	// publish event for worker
	_ = h.queue.Publish(c.Request.Context(), "document.uploaded", map[string]interface{}{
		"document_id": doc.ID,
		"course_id":   doc.CourseID,
		"text":        req.Content,
	})
	response.Success(c, http.StatusAccepted, gin.H{
		"document_id": doc.ID,
		"status":      "pending",
	})
}
package handler

import (
	"net/http"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetUploadURL(c *gin.Context) {
	role := getRole(c)
	if role != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅候选人可上传简历"})
		return
	}

	var req struct {
		Filename string `json:"filename" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.OSS.GetUploadURL(c.Request.Context(), &pb.GetUploadURLRequest{
		UserId:   userID,
		Filename: req.Filename,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetDownloadURL(c *gin.Context) {
	var req struct {
		FileKey string `json:"file_key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	resp, err := h.client.OSS.GetDownloadURL(c.Request.Context(), &pb.GetDownloadURLRequest{
		FileKey: req.FileKey,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SendMessage(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可使用AI对话"})
		return
	}

	var req struct {
		Message string `json:"message" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Chat.SendMessage(c.Request.Context(), &pb.SendMessageRequest{
		HrId:    userID,
		Message: req.Message,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetChatHistory(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可查看对话历史"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Chat.GetChatHistory(c.Request.Context(), &pb.GetChatHistoryRequest{
		HrId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

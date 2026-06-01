package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateProfile(c *gin.Context) {
	role := getRole(c)
	if role != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅候选人可创建档案"})
		return
	}

	var req struct {
		Name       string `json:"name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Education  string `json:"education" binding:"required"`
		School     string `json:"school" binding:"required"`
		Experience string `json:"experience" binding:"required"`
		Skills     string `json:"skills" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Profile.CreateProfile(c.Request.Context(), &pb.CreateProfileRequest{
		UserId:     userID,
		Name:       req.Name,
		Phone:      req.Phone,
		Education:  req.Education,
		School:     req.School,
		Experience: req.Experience,
		Skills:     req.Skills,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	role := getRole(c)
	if role != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅候选人可修改档案"})
		return
	}

	var req struct {
		Name       string `json:"name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Education  string `json:"education" binding:"required"`
		School     string `json:"school" binding:"required"`
		Experience string `json:"experience" binding:"required"`
		Skills     string `json:"skills" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Profile.UpdateProfile(c.Request.Context(), &pb.UpdateProfileRequest{
		UserId:     userID,
		Name:       req.Name,
		Phone:      req.Phone,
		Education:  req.Education,
		School:     req.School,
		Experience: req.Experience,
		Skills:     req.Skills,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := getUserID(c)
	resp, err := h.client.Profile.GetProfile(c.Request.Context(), &pb.GetProfileRequest{
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Apply(c *gin.Context) {
	role := getRole(c)
	if role != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅候选人可投递岗位"})
		return
	}

	var req struct {
		JobId int64 `json:"job_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Application.Apply(c.Request.Context(), &pb.ApplyRequest{
		JobId:       req.JobId,
		CandidateId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListApplicationsByJob(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可查看岗位投递"})
		return
	}

	jobID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := getUserID(c)

	resp, err := h.client.Application.ListApplicationsByJob(c.Request.Context(), &pb.ListAppsByJobRequest{
		JobId:    jobID,
		HrId:     userID,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListMyApplications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := getUserID(c)

	resp, err := h.client.Application.ListApplicationsByCandidate(c.Request.Context(), &pb.ListAppsByCandidateRequest{
		CandidateId: userID,
		Page:        int32(page),
		PageSize:    int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListAllApplicationsForHR(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可查看"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := getUserID(c)

	resp, err := h.client.Application.ListAllApplicationsForHR(c.Request.Context(), &pb.ListAllAppsForHRRequest{
		HrId:     userID,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

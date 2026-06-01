package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/internal/grpcclient"
	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	client *grpcclient.Client
}

func NewHandler(client *grpcclient.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     int32  `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	resp, err := h.client.User.Register(c.Request.Context(), &pb.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	resp, err := h.client.User.Login(c.Request.Context(), &pb.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetUserInfo(c *gin.Context) {
	userID := getUserID(c)
	resp, err := h.client.User.GetUserInfo(c.Request.Context(), &pb.GetUserInfoRequest{
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) CreateJob(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可创建岗位"})
		return
	}

	var req struct {
		Title        string `json:"title" binding:"required"`
		Description  string `json:"description" binding:"required"`
		Requirements string `json:"requirements" binding:"required"`
		Salary       string `json:"salary"`
		Location     string `json:"location"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Job.CreateJob(c.Request.Context(), &pb.CreateJobRequest{
		HrId:         userID,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateJob(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可修改岗位"})
		return
	}

	jobID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Title        string `json:"title" binding:"required"`
		Description  string `json:"description" binding:"required"`
		Requirements string `json:"requirements" binding:"required"`
		Salary       string `json:"salary"`
		Location     string `json:"location"`
		Status       int32  `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	userID := getUserID(c)
	resp, err := h.client.Job.UpdateJob(c.Request.Context(), &pb.UpdateJobRequest{
		JobId:        jobID,
		HrId:         userID,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
		Status:       req.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) DeleteJob(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可删除岗位"})
		return
	}

	jobID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID := getUserID(c)

	resp, err := h.client.Job.DeleteJob(c.Request.Context(), &pb.DeleteJobRequest{
		JobId: jobID,
		HrId:  userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetJob(c *gin.Context) {
	jobID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	resp, err := h.client.Job.GetJob(c.Request.Context(), &pb.GetJobRequest{
		JobId: jobID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")

	resp, err := h.client.Job.ListJobs(c.Request.Context(), &pb.ListJobsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
		Keyword:  keyword,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListHRJobs(c *gin.Context) {
	role := getRole(c)
	if role != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅HR可查看"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := getUserID(c)

	resp, err := h.client.Job.ListHRJobs(c.Request.Context(), &pb.ListHRJobsRequest{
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

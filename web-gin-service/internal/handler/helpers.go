package handler

import "github.com/gin-gonic/gin"

func getUserID(c *gin.Context) int64 {
	val, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	if v, ok := val.(int64); ok {
		return v
	}
	return 0
}

func getRole(c *gin.Context) int32 {
	val, exists := c.Get("role")
	if !exists {
		return 0
	}
	if v, ok := val.(int32); ok {
		return v
	}
	return 0
}

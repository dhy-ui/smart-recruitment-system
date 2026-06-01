package main

import (
	"encoding/json"
	"log"
	"os"

	"web-gin-service/internal/grpcclient"
	"web-gin-service/internal/handler"
	"web-gin-service/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Config struct {
	Server struct {
		Port string `json:"port"`
	} `json:"server"`
	GRPC struct {
		LogicAddr string `json:"logic_addr"`
	} `json:"grpc"`
	JWT struct {
		Secret string `json:"secret"`
	} `json:"jwt"`
}

func main() {
	data, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}

	client, err := grpcclient.NewClient(cfg.GRPC.LogicAddr)
	if err != nil {
		log.Fatalf("Failed to connect to logic service: %v", err)
	}
	defer client.Close()

	h := handler.NewHandler(client)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	public := r.Group("/api")
	{
		public.POST("/register", h.Register)
		public.POST("/login", h.Login)
		public.GET("/jobs", h.ListJobs)
		public.GET("/jobs/:id", h.GetJob)
	}

	auth := r.Group("/api")
	auth.Use(middleware.JWTAuth(cfg.JWT.Secret))
	{
		auth.GET("/user/info", h.GetUserInfo)

		auth.POST("/jobs", h.CreateJob)
		auth.PUT("/jobs/:id", h.UpdateJob)
		auth.DELETE("/jobs/:id", h.DeleteJob)
		auth.GET("/hr/jobs", h.ListHRJobs)

		auth.POST("/profile", h.CreateProfile)
		auth.PUT("/profile", h.UpdateProfile)
		auth.GET("/profile", h.GetProfile)

		auth.POST("/apply", h.Apply)
		auth.GET("/applications/job/:id", h.ListApplicationsByJob)
		auth.GET("/applications/my", h.ListMyApplications)
		auth.GET("/hr/applications", h.ListAllApplicationsForHR)

		auth.POST("/oss/upload-url", h.GetUploadURL)
		auth.POST("/oss/download-url", h.GetDownloadURL)

		auth.POST("/chat/send", h.SendMessage)
		auth.GET("/chat/history", h.GetChatHistory)
	}

	log.Printf("Web Gin service started on %s\n", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

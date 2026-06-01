package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"

	"logic-grpc-service/internal/ai"
	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/service"
	"logic-grpc-service/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

type jsonCodec struct{}

func (jsonCodec) Marshal(v interface{}) ([]byte, error)      { return json.Marshal(v) }
func (jsonCodec) Unmarshal(data []byte, v interface{}) error { return json.Unmarshal(data, v) }
func (jsonCodec) Name() string                               { return "json" }

func init() {
	encoding.RegisterCodec(jsonCodec{})
}

func main() {
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	d, err := dao.NewDao(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	ossClient, err := oss.NewOSSClient(cfg.OSS)
	if err != nil {
		log.Fatalf("Failed to create OSS client: %v", err)
	}

	aiService, err := ai.NewAIService(cfg.AI.APIKey, cfg.AI.Model, cfg.AI.BaseURL, d)
	if err != nil {
		log.Fatalf("Failed to create AI service: %v", err)
	}

	svc := service.NewRecruitmentService(d, ossClient, aiService, cfg.JWT)

	lis, err := net.Listen("tcp", cfg.Server.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, svc)
	pb.RegisterJobServiceServer(grpcServer, svc)
	pb.RegisterProfileServiceServer(grpcServer, svc)
	pb.RegisterApplicationServiceServer(grpcServer, svc)
	pb.RegisterOSSServiceServer(grpcServer, svc)
	pb.RegisterChatServiceServer(grpcServer, svc)

	fmt.Printf("Logic gRPC service started on %s\n", cfg.Server.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

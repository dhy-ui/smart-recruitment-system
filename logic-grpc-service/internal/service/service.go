package service

import (
	"logic-grpc-service/internal/ai"
	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/oss"
	"logic-grpc-service/pb"
)

type RecruitmentService struct {
	pb.UnimplementedUserServiceServer
	pb.UnimplementedJobServiceServer
	pb.UnimplementedProfileServiceServer
	pb.UnimplementedApplicationServiceServer
	pb.UnimplementedOSSServiceServer
	pb.UnimplementedChatServiceServer

	dao       *dao.Dao
	ossClient *oss.OSSClient
	aiService *ai.AIService
	jwtCfg    config.JWTConfig
}

func NewRecruitmentService(d *dao.Dao, o *oss.OSSClient, a *ai.AIService, jwtCfg config.JWTConfig) *RecruitmentService {
	return &RecruitmentService{
		dao:       d,
		ossClient: o,
		aiService: a,
		jwtCfg:    jwtCfg,
	}
}

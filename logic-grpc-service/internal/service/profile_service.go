package service

import (
	"context"
	"fmt"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"
)

func (s *RecruitmentService) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.CreateProfileResponse, error) {
	profile := &model.CandidateProfile{
		UserID:     req.UserId,
		Name:       req.Name,
		Phone:      req.Phone,
		Education:  req.Education,
		School:     req.School,
		Experience: req.Experience,
		Skills:     req.Skills,
	}

	if err := s.dao.CreateProfile(profile); err != nil {
		return nil, fmt.Errorf("failed to create profile: %w", err)
	}

	return &pb.CreateProfileResponse{
		ProfileId: profile.ID,
		Message:   "档案创建成功",
	}, nil
}

func (s *RecruitmentService) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	profile := &model.CandidateProfile{
		UserID:     req.UserId,
		Name:       req.Name,
		Phone:      req.Phone,
		Education:  req.Education,
		School:     req.School,
		Experience: req.Experience,
		Skills:     req.Skills,
	}

	if err := s.dao.UpdateProfile(profile); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	return &pb.UpdateProfileResponse{Message: "档案更新成功"}, nil
}

func (s *RecruitmentService) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.GetProfileResponse, error) {
	profile, err := s.dao.GetProfileByUserID(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("profile not found")
	}

	return &pb.GetProfileResponse{
		Id:         profile.ID,
		UserId:     profile.UserID,
		Name:       profile.Name,
		Phone:      profile.Phone,
		Education:  profile.Education,
		School:     profile.School,
		Experience: profile.Experience,
		Skills:     profile.Skills,
		ResumeUrl:  profile.ResumeURL,
	}, nil
}

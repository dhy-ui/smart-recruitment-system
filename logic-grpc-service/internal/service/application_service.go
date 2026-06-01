package service

import (
	"context"
	"fmt"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"
)

func (s *RecruitmentService) Apply(ctx context.Context, req *pb.ApplyRequest) (*pb.ApplyResponse, error) {
	profile, err := s.dao.GetProfileByUserID(req.CandidateId)
	if err != nil {
		return nil, fmt.Errorf("请先完善个人资料")
	}

	if profile.ResumeURL == "" {
		return nil, fmt.Errorf("请先上传简历")
	}

	_, err = s.dao.GetApplication(req.JobId, req.CandidateId)
	if err == nil {
		return nil, fmt.Errorf("您已投递过该岗位")
	}

	app := &model.Application{
		JobID:       req.JobId,
		CandidateID: req.CandidateId,
		Status:      1,
	}

	if err := s.dao.CreateApplication(app); err != nil {
		return nil, fmt.Errorf("failed to apply: %w", err)
	}

	return &pb.ApplyResponse{
		ApplicationId: app.ID,
		Message:       "投递成功",
	}, nil
}

func (s *RecruitmentService) ListApplicationsByJob(ctx context.Context, req *pb.ListAppsByJobRequest) (*pb.ListAppsResponse, error) {
	job, err := s.dao.GetJobByID(req.JobId)
	if err != nil {
		return nil, fmt.Errorf("job not found")
	}
	if job.HrID != req.HrId {
		return nil, fmt.Errorf("无权查看他人岗位的投递")
	}

	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	apps, total, err := s.dao.ListApplicationsByJob(req.JobId, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	return s.buildAppsResponse(apps, total)
}

func (s *RecruitmentService) ListApplicationsByCandidate(ctx context.Context, req *pb.ListAppsByCandidateRequest) (*pb.ListAppsResponse, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	apps, total, err := s.dao.ListApplicationsByCandidate(req.CandidateId, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	return s.buildAppsResponse(apps, total)
}

func (s *RecruitmentService) ListAllApplicationsForHR(ctx context.Context, req *pb.ListAllAppsForHRRequest) (*pb.ListAppsResponse, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	apps, total, err := s.dao.ListApplicationsForHR(req.HrId, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	return s.buildAppsResponse(apps, total)
}

func (s *RecruitmentService) buildAppsResponse(apps []model.Application, total int64) (*pb.ListAppsResponse, error) {
	var pbApps []*pb.ApplicationInfo
	for _, app := range apps {
		info := &pb.ApplicationInfo{
			Id:          app.ID,
			JobId:       app.JobID,
			CandidateId: app.CandidateID,
			Status:      int32(app.Status),
			CreatedAt:   app.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		job, err := s.dao.GetJobByID(app.JobID)
		if err == nil {
			info.JobTitle = job.Title
		}

		profile, err := s.dao.GetProfileByUserID(app.CandidateID)
		if err == nil {
			info.CandidateName = profile.Name
			info.CandidatePhone = profile.Phone
			info.CandidateEducation = profile.Education
			info.CandidateSchool = profile.School
			info.CandidateSkills = profile.Skills
			info.ResumeUrl = profile.ResumeURL
		}

		pbApps = append(pbApps, info)
	}

	return &pb.ListAppsResponse{Applications: pbApps, Total: total}, nil
}

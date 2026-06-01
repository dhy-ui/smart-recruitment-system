package service

import (
	"context"
	"fmt"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"
)

func (s *RecruitmentService) CreateJob(ctx context.Context, req *pb.CreateJobRequest) (*pb.CreateJobResponse, error) {
	job := &model.Job{
		HrID:         req.HrId,
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		Salary:       req.Salary,
		Location:     req.Location,
		Status:       1,
	}

	if err := s.dao.CreateJob(job); err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	return &pb.CreateJobResponse{
		JobId:   job.ID,
		Message: "岗位创建成功",
	}, nil
}

func (s *RecruitmentService) UpdateJob(ctx context.Context, req *pb.UpdateJobRequest) (*pb.UpdateJobResponse, error) {
	job, err := s.dao.GetJobByID(req.JobId)
	if err != nil {
		return nil, fmt.Errorf("job not found")
	}

	if job.HrID != req.HrId {
		return nil, fmt.Errorf("无权操作他人岗位")
	}

	job.Title = req.Title
	job.Description = req.Description
	job.Requirements = req.Requirements
	job.Salary = req.Salary
	job.Location = req.Location
	job.Status = req.Status

	if err := s.dao.UpdateJob(job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	return &pb.UpdateJobResponse{Message: "岗位更新成功"}, nil
}

func (s *RecruitmentService) DeleteJob(ctx context.Context, req *pb.DeleteJobRequest) (*pb.DeleteJobResponse, error) {
	job, err := s.dao.GetJobByID(req.JobId)
	if err != nil {
		return nil, fmt.Errorf("job not found")
	}

	if job.HrID != req.HrId {
		return nil, fmt.Errorf("无权操作他人岗位")
	}

	if err := s.dao.DeleteJob(req.JobId); err != nil {
		return nil, fmt.Errorf("failed to delete job: %w", err)
	}

	return &pb.DeleteJobResponse{Message: "岗位删除成功"}, nil
}

func (s *RecruitmentService) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.GetJobResponse, error) {
	job, err := s.dao.GetJobByID(req.JobId)
	if err != nil {
		return nil, fmt.Errorf("job not found")
	}

	return &pb.GetJobResponse{
		Id:           job.ID,
		HrId:         job.HrID,
		Title:        job.Title,
		Description:  job.Description,
		Requirements: job.Requirements,
		Salary:       job.Salary,
		Location:     job.Location,
		Status:       int32(job.Status),
		CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *RecruitmentService) ListJobs(ctx context.Context, req *pb.ListJobsRequest) (*pb.ListJobsResponse, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	jobs, total, err := s.dao.ListJobs(page, pageSize, req.Keyword)
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}

	var pbJobs []*pb.GetJobResponse
	for _, job := range jobs {
		pbJobs = append(pbJobs, &pb.GetJobResponse{
			Id:           job.ID,
			HrId:         job.HrID,
			Title:        job.Title,
			Description:  job.Description,
			Requirements: job.Requirements,
			Salary:       job.Salary,
			Location:     job.Location,
			Status:       int32(job.Status),
			CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pb.ListJobsResponse{Jobs: pbJobs, Total: total}, nil
}

func (s *RecruitmentService) ListHRJobs(ctx context.Context, req *pb.ListHRJobsRequest) (*pb.ListJobsResponse, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	jobs, total, err := s.dao.ListJobsByHR(req.HrId, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list HR jobs: %w", err)
	}

	var pbJobs []*pb.GetJobResponse
	for _, job := range jobs {
		pbJobs = append(pbJobs, &pb.GetJobResponse{
			Id:           job.ID,
			HrId:         job.HrID,
			Title:        job.Title,
			Description:  job.Description,
			Requirements: job.Requirements,
			Salary:       job.Salary,
			Location:     job.Location,
			Status:       int32(job.Status),
			CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pb.ListJobsResponse{Jobs: pbJobs, Total: total}, nil
}

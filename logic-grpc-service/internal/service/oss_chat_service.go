package service

import (
	"context"
	"fmt"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"
)

func (s *RecruitmentService) GetUploadURL(ctx context.Context, req *pb.GetUploadURLRequest) (*pb.GetUploadURLResponse, error) {
	if !s.ossClient.ValidateFileType(req.Filename) {
		return nil, fmt.Errorf("仅支持 PDF、DOC、DOCX 格式的简历文件")
	}

	fileKey := s.ossClient.GenerateFileKey(req.UserId, req.Filename)

	uploadURL, err := s.ossClient.GenerateUploadURL(fileKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate upload URL: %w", err)
	}

	if err := s.dao.UpdateResumeURL(req.UserId, fileKey); err != nil {
		return nil, fmt.Errorf("failed to update resume URL: %w", err)
	}

	return &pb.GetUploadURLResponse{
		UploadUrl: uploadURL,
		FileKey:   fileKey,
	}, nil
}

func (s *RecruitmentService) GetDownloadURL(ctx context.Context, req *pb.GetDownloadURLRequest) (*pb.GetDownloadURLResponse, error) {
	downloadURL, err := s.ossClient.GenerateDownloadURL(req.FileKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate download URL: %w", err)
	}

	return &pb.GetDownloadURLResponse{DownloadUrl: downloadURL}, nil
}

func (s *RecruitmentService) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	userMsg := &model.ChatHistory{
		HrID:    req.HrId,
		Role:    "user",
		Content: req.Message,
	}
	s.dao.SaveChatMessage(userMsg)

	reply, err := s.aiService.Chat(ctx, req.HrId, req.Message)
	if err != nil {
		return nil, fmt.Errorf("AI service error: %w", err)
	}

	assistantMsg := &model.ChatHistory{
		HrID:    req.HrId,
		Role:    "assistant",
		Content: reply,
	}
	s.dao.SaveChatMessage(assistantMsg)

	return &pb.SendMessageResponse{Reply: reply}, nil
}

func (s *RecruitmentService) GetChatHistory(ctx context.Context, req *pb.GetChatHistoryRequest) (*pb.GetChatHistoryResponse, error) {
	messages, err := s.dao.GetChatHistory(req.HrId)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat history: %w", err)
	}

	var pbMessages []*pb.ChatMessage
	for _, msg := range messages {
		pbMessages = append(pbMessages, &pb.ChatMessage{
			Id:        msg.ID,
			Role:      msg.Role,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pb.GetChatHistoryResponse{Messages: pbMessages}, nil
}

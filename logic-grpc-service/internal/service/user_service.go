package service

import (
	"context"
	"fmt"
	"time"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *RecruitmentService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Role:     req.Role,
	}

	if err := s.dao.CreateUser(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &pb.RegisterResponse{
		UserId:  user.ID,
		Message: "注册成功",
	}, nil
}

func (s *RecruitmentService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	user, err := s.dao.GetUserByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	token, err := s.generateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &pb.LoginResponse{
		UserId:   user.ID,
		Username: user.Username,
		Role:     int32(user.Role),
		Token:    token,
	}, nil
}

func (s *RecruitmentService) GetUserInfo(ctx context.Context, req *pb.GetUserInfoRequest) (*pb.GetUserInfoResponse, error) {
	user, err := s.dao.GetUserByID(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return &pb.GetUserInfoResponse{
		UserId:   user.ID,
		Username: user.Username,
		Role:     int32(user.Role),
	}, nil
}

func (s *RecruitmentService) generateToken(userID int64, username string, role int32) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Duration(s.jwtCfg.Expire) * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtCfg.Secret))
}

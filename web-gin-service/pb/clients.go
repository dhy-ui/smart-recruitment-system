package pb

import (
	"context"

	"google.golang.org/grpc"
)

type UserServiceClient interface {
	Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*RegisterResponse, error)
	Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	GetUserInfo(ctx context.Context, in *GetUserInfoRequest, opts ...grpc.CallOption) (*GetUserInfoResponse, error)
}

type JobServiceClient interface {
	CreateJob(ctx context.Context, in *CreateJobRequest, opts ...grpc.CallOption) (*CreateJobResponse, error)
	UpdateJob(ctx context.Context, in *UpdateJobRequest, opts ...grpc.CallOption) (*UpdateJobResponse, error)
	DeleteJob(ctx context.Context, in *DeleteJobRequest, opts ...grpc.CallOption) (*DeleteJobResponse, error)
	GetJob(ctx context.Context, in *GetJobRequest, opts ...grpc.CallOption) (*GetJobResponse, error)
	ListJobs(ctx context.Context, in *ListJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error)
	ListHRJobs(ctx context.Context, in *ListHRJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error)
}

type ProfileServiceClient interface {
	CreateProfile(ctx context.Context, in *CreateProfileRequest, opts ...grpc.CallOption) (*CreateProfileResponse, error)
	UpdateProfile(ctx context.Context, in *UpdateProfileRequest, opts ...grpc.CallOption) (*UpdateProfileResponse, error)
	GetProfile(ctx context.Context, in *GetProfileRequest, opts ...grpc.CallOption) (*GetProfileResponse, error)
}

type ApplicationServiceClient interface {
	Apply(ctx context.Context, in *ApplyRequest, opts ...grpc.CallOption) (*ApplyResponse, error)
	ListApplicationsByJob(ctx context.Context, in *ListAppsByJobRequest, opts ...grpc.CallOption) (*ListAppsResponse, error)
	ListApplicationsByCandidate(ctx context.Context, in *ListAppsByCandidateRequest, opts ...grpc.CallOption) (*ListAppsResponse, error)
	ListAllApplicationsForHR(ctx context.Context, in *ListAllAppsForHRRequest, opts ...grpc.CallOption) (*ListAppsResponse, error)
}

type OSSServiceClient interface {
	GetUploadURL(ctx context.Context, in *GetUploadURLRequest, opts ...grpc.CallOption) (*GetUploadURLResponse, error)
	GetDownloadURL(ctx context.Context, in *GetDownloadURLRequest, opts ...grpc.CallOption) (*GetDownloadURLResponse, error)
}

type ChatServiceClient interface {
	SendMessage(ctx context.Context, in *SendMessageRequest, opts ...grpc.CallOption) (*SendMessageResponse, error)
	GetChatHistory(ctx context.Context, in *GetChatHistoryRequest, opts ...grpc.CallOption) (*GetChatHistoryResponse, error)
}

// Client implementations
type userServiceClient struct{ cc grpc.ClientConnInterface }

func NewUserServiceClient(cc grpc.ClientConnInterface) UserServiceClient {
	return &userServiceClient{cc}
}
func (c *userServiceClient) Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*RegisterResponse, error) {
	out := new(RegisterResponse)
	err := c.cc.Invoke(ctx, "/recruitment.UserService/Register", in, out, opts...)
	return out, err
}
func (c *userServiceClient) Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	out := new(LoginResponse)
	err := c.cc.Invoke(ctx, "/recruitment.UserService/Login", in, out, opts...)
	return out, err
}
func (c *userServiceClient) GetUserInfo(ctx context.Context, in *GetUserInfoRequest, opts ...grpc.CallOption) (*GetUserInfoResponse, error) {
	out := new(GetUserInfoResponse)
	err := c.cc.Invoke(ctx, "/recruitment.UserService/GetUserInfo", in, out, opts...)
	return out, err
}

type jobServiceClient struct{ cc grpc.ClientConnInterface }

func NewJobServiceClient(cc grpc.ClientConnInterface) JobServiceClient {
	return &jobServiceClient{cc}
}
func (c *jobServiceClient) CreateJob(ctx context.Context, in *CreateJobRequest, opts ...grpc.CallOption) (*CreateJobResponse, error) {
	out := new(CreateJobResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/CreateJob", in, out, opts...)
	return out, err
}
func (c *jobServiceClient) UpdateJob(ctx context.Context, in *UpdateJobRequest, opts ...grpc.CallOption) (*UpdateJobResponse, error) {
	out := new(UpdateJobResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/UpdateJob", in, out, opts...)
	return out, err
}
func (c *jobServiceClient) DeleteJob(ctx context.Context, in *DeleteJobRequest, opts ...grpc.CallOption) (*DeleteJobResponse, error) {
	out := new(DeleteJobResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/DeleteJob", in, out, opts...)
	return out, err
}
func (c *jobServiceClient) GetJob(ctx context.Context, in *GetJobRequest, opts ...grpc.CallOption) (*GetJobResponse, error) {
	out := new(GetJobResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/GetJob", in, out, opts...)
	return out, err
}
func (c *jobServiceClient) ListJobs(ctx context.Context, in *ListJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error) {
	out := new(ListJobsResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/ListJobs", in, out, opts...)
	return out, err
}
func (c *jobServiceClient) ListHRJobs(ctx context.Context, in *ListHRJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error) {
	out := new(ListJobsResponse)
	err := c.cc.Invoke(ctx, "/recruitment.JobService/ListHRJobs", in, out, opts...)
	return out, err
}

type profileServiceClient struct{ cc grpc.ClientConnInterface }

func NewProfileServiceClient(cc grpc.ClientConnInterface) ProfileServiceClient {
	return &profileServiceClient{cc}
}
func (c *profileServiceClient) CreateProfile(ctx context.Context, in *CreateProfileRequest, opts ...grpc.CallOption) (*CreateProfileResponse, error) {
	out := new(CreateProfileResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ProfileService/CreateProfile", in, out, opts...)
	return out, err
}
func (c *profileServiceClient) UpdateProfile(ctx context.Context, in *UpdateProfileRequest, opts ...grpc.CallOption) (*UpdateProfileResponse, error) {
	out := new(UpdateProfileResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ProfileService/UpdateProfile", in, out, opts...)
	return out, err
}
func (c *profileServiceClient) GetProfile(ctx context.Context, in *GetProfileRequest, opts ...grpc.CallOption) (*GetProfileResponse, error) {
	out := new(GetProfileResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ProfileService/GetProfile", in, out, opts...)
	return out, err
}

type applicationServiceClient struct{ cc grpc.ClientConnInterface }

func NewApplicationServiceClient(cc grpc.ClientConnInterface) ApplicationServiceClient {
	return &applicationServiceClient{cc}
}
func (c *applicationServiceClient) Apply(ctx context.Context, in *ApplyRequest, opts ...grpc.CallOption) (*ApplyResponse, error) {
	out := new(ApplyResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ApplicationService/Apply", in, out, opts...)
	return out, err
}
func (c *applicationServiceClient) ListApplicationsByJob(ctx context.Context, in *ListAppsByJobRequest, opts ...grpc.CallOption) (*ListAppsResponse, error) {
	out := new(ListAppsResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ApplicationService/ListApplicationsByJob", in, out, opts...)
	return out, err
}
func (c *applicationServiceClient) ListApplicationsByCandidate(ctx context.Context, in *ListAppsByCandidateRequest, opts ...grpc.CallOption) (*ListAppsResponse, error) {
	out := new(ListAppsResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ApplicationService/ListApplicationsByCandidate", in, out, opts...)
	return out, err
}
func (c *applicationServiceClient) ListAllApplicationsForHR(ctx context.Context, in *ListAllAppsForHRRequest, opts ...grpc.CallOption) (*ListAppsResponse, error) {
	out := new(ListAppsResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ApplicationService/ListAllApplicationsForHR", in, out, opts...)
	return out, err
}

type ossServiceClient struct{ cc grpc.ClientConnInterface }

func NewOSSServiceClient(cc grpc.ClientConnInterface) OSSServiceClient {
	return &ossServiceClient{cc}
}
func (c *ossServiceClient) GetUploadURL(ctx context.Context, in *GetUploadURLRequest, opts ...grpc.CallOption) (*GetUploadURLResponse, error) {
	out := new(GetUploadURLResponse)
	err := c.cc.Invoke(ctx, "/recruitment.OSSService/GetUploadURL", in, out, opts...)
	return out, err
}
func (c *ossServiceClient) GetDownloadURL(ctx context.Context, in *GetDownloadURLRequest, opts ...grpc.CallOption) (*GetDownloadURLResponse, error) {
	out := new(GetDownloadURLResponse)
	err := c.cc.Invoke(ctx, "/recruitment.OSSService/GetDownloadURL", in, out, opts...)
	return out, err
}

type chatServiceClient struct{ cc grpc.ClientConnInterface }

func NewChatServiceClient(cc grpc.ClientConnInterface) ChatServiceClient {
	return &chatServiceClient{cc}
}
func (c *chatServiceClient) SendMessage(ctx context.Context, in *SendMessageRequest, opts ...grpc.CallOption) (*SendMessageResponse, error) {
	out := new(SendMessageResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ChatService/SendMessage", in, out, opts...)
	return out, err
}
func (c *chatServiceClient) GetChatHistory(ctx context.Context, in *GetChatHistoryRequest, opts ...grpc.CallOption) (*GetChatHistoryResponse, error) {
	out := new(GetChatHistoryResponse)
	err := c.cc.Invoke(ctx, "/recruitment.ChatService/GetChatHistory", in, out, opts...)
	return out, err
}

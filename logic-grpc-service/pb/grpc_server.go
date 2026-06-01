package pb

import (
	"context"

	"google.golang.org/grpc"
)

func RegisterUserServiceServer(s *grpc.Server, srv UserServiceServer) {
	s.RegisterService(&_UserService_serviceDesc, srv)
}

func RegisterJobServiceServer(s *grpc.Server, srv JobServiceServer) {
	s.RegisterService(&_JobService_serviceDesc, srv)
}

func RegisterProfileServiceServer(s *grpc.Server, srv ProfileServiceServer) {
	s.RegisterService(&_ProfileService_serviceDesc, srv)
}

func RegisterApplicationServiceServer(s *grpc.Server, srv ApplicationServiceServer) {
	s.RegisterService(&_ApplicationService_serviceDesc, srv)
}

func RegisterOSSServiceServer(s *grpc.Server, srv OSSServiceServer) {
	s.RegisterService(&_OSSService_serviceDesc, srv)
}

func RegisterChatServiceServer(s *grpc.Server, srv ChatServiceServer) {
	s.RegisterService(&_ChatService_serviceDesc, srv)
}

var _UserService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.UserService",
	HandlerType: (*UserServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Register", Handler: _UserService_Register_Handler},
		{MethodName: "Login", Handler: _UserService_Login_Handler},
		{MethodName: "GetUserInfo", Handler: _UserService_GetUserInfo_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

var _JobService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.JobService",
	HandlerType: (*JobServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateJob", Handler: _JobService_CreateJob_Handler},
		{MethodName: "UpdateJob", Handler: _JobService_UpdateJob_Handler},
		{MethodName: "DeleteJob", Handler: _JobService_DeleteJob_Handler},
		{MethodName: "GetJob", Handler: _JobService_GetJob_Handler},
		{MethodName: "ListJobs", Handler: _JobService_ListJobs_Handler},
		{MethodName: "ListHRJobs", Handler: _JobService_ListHRJobs_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

var _ProfileService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.ProfileService",
	HandlerType: (*ProfileServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateProfile", Handler: _ProfileService_CreateProfile_Handler},
		{MethodName: "UpdateProfile", Handler: _ProfileService_UpdateProfile_Handler},
		{MethodName: "GetProfile", Handler: _ProfileService_GetProfile_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

var _ApplicationService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.ApplicationService",
	HandlerType: (*ApplicationServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Apply", Handler: _ApplicationService_Apply_Handler},
		{MethodName: "ListApplicationsByJob", Handler: _ApplicationService_ListApplicationsByJob_Handler},
		{MethodName: "ListApplicationsByCandidate", Handler: _ApplicationService_ListApplicationsByCandidate_Handler},
		{MethodName: "ListAllApplicationsForHR", Handler: _ApplicationService_ListAllApplicationsForHR_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

var _OSSService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.OSSService",
	HandlerType: (*OSSServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "GetUploadURL", Handler: _OSSService_GetUploadURL_Handler},
		{MethodName: "GetDownloadURL", Handler: _OSSService_GetDownloadURL_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

var _ChatService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.ChatService",
	HandlerType: (*ChatServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "SendMessage", Handler: _ChatService_SendMessage_Handler},
		{MethodName: "GetChatHistory", Handler: _ChatService_GetChatHistory_Handler},
	},
	Streams: []grpc.StreamDesc{},
}

func _UserService_Register_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RegisterRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserServiceServer).Register(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/recruitment.UserService/Register"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserServiceServer).Register(ctx, req.(*RegisterRequest))
	})
}

func _UserService_Login_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(LoginRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserServiceServer).Login(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/recruitment.UserService/Login"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserServiceServer).Login(ctx, req.(*LoginRequest))
	})
}

func _UserService_GetUserInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(UserServiceServer).GetUserInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/recruitment.UserService/GetUserInfo"}
	return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(UserServiceServer).GetUserInfo(ctx, req.(*GetUserInfoRequest))
	})
}

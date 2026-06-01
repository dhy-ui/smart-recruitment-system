package grpcclient

import (
	"web-gin-service/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn        *grpc.ClientConn
	User        pb.UserServiceClient
	Job         pb.JobServiceClient
	Profile     pb.ProfileServiceClient
	Application pb.ApplicationServiceClient
	OSS         pb.OSSServiceClient
	Chat        pb.ChatServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.ForceCodec(JSONCodec{})),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:        conn,
		User:        pb.NewUserServiceClient(conn),
		Job:         pb.NewJobServiceClient(conn),
		Profile:     pb.NewProfileServiceClient(conn),
		Application: pb.NewApplicationServiceClient(conn),
		OSS:         pb.NewOSSServiceClient(conn),
		Chat:        pb.NewChatServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

type JSONCodec struct{}

func (JSONCodec) Marshal(v interface{}) ([]byte, error) {
	return pb.JSONMarshal(v)
}

func (JSONCodec) Unmarshal(data []byte, v interface{}) error {
	return pb.JSONUnmarshal(data, v)
}

func (JSONCodec) Name() string {
	return "json"
}

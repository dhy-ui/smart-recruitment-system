package oss

import (
	"fmt"
	"net/http"
	"time"

	"logic-grpc-service/internal/config"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type OSSClient struct {
	client *oss.Client
	bucket *oss.Bucket
	cfg    config.OSSConfig
}

func NewOSSClient(cfg config.OSSConfig) (*OSSClient, error) {
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %w", err)
	}

	bucket, err := client.Bucket(cfg.BucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %w", err)
	}

	return &OSSClient{
		client: client,
		bucket: bucket,
		cfg:    cfg,
	}, nil
}

func (o *OSSClient) GenerateUploadURL(fileKey string) (string, error) {
	signedURL, err := o.bucket.SignURL(fileKey, oss.HTTPPut, 600,
		oss.ContentType("application/octet-stream"))
	if err != nil {
		return "", fmt.Errorf("failed to generate upload URL: %w", err)
	}
	return signedURL, nil
}

func (o *OSSClient) GenerateDownloadURL(fileKey string) (string, error) {
	signedURL, err := o.bucket.SignURL(fileKey, oss.HTTPGet, 3600)
	if err != nil {
		return "", fmt.Errorf("failed to generate download URL: %w", err)
	}
	return signedURL, nil
}

func (o *OSSClient) ValidateFileType(filename string) bool {
	allowedTypes := map[string]bool{
		".pdf":  true,
		".doc":  true,
		".docx": true,
	}

	ext := getFileExtension(filename)
	return allowedTypes[ext]
}

func (o *OSSClient) ValidateFileHeader(data []byte) bool {
	contentType := http.DetectContentType(data)
	allowedContentTypes := map[string]bool{
		"application/pdf":                                                          true,
		"application/msword":                                                       true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document":  true,
		"application/zip": true, // docx files are detected as zip
	}
	return allowedContentTypes[contentType]
}

func (o *OSSClient) GenerateFileKey(userID int64, filename string) string {
	timestamp := time.Now().UnixNano()
	ext := getFileExtension(filename)
	return fmt.Sprintf("resumes/%d/%d%s", userID, timestamp, ext)
}

func getFileExtension(filename string) string {
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			return filename[i:]
		}
	}
	return ""
}

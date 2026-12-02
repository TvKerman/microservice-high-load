package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
	client  *minio.Client
	bucket  string
	enabled bool
}

type S3AuditRecord struct {
	Action    string    `json:"action"`
	UserID    int       `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}

func NewIntegrationService() (*IntegrationService, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	accessKey := os.Getenv("S3_ACCESS_KEY")
	secretKey := os.Getenv("S3_SECRET_KEY")
	bucket := os.Getenv("S3_BUCKET")

	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		log.Println("[S3] integration disabled: missing S3_* env vars")
		return &IntegrationService{enabled: false}, nil
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("bucket check: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
		log.Printf("[S3] bucket %q created", bucket)
	}

	return &IntegrationService{
		client:  client,
		bucket:  bucket,
		enabled: true,
	}, nil
}

func (s *IntegrationService) LogAuditAsync(action string, userID int) {
	if !s.enabled {
		return
	}

	go func() {
		record := S3AuditRecord{
			Action:    action,
			UserID:    userID,
			Timestamp: time.Now().UTC(),
			Source:    "user-service",
		}

		data, err := json.Marshal(record)
		if err != nil {
			log.Printf("[S3] marshal error: %v", err)
			return
		}

		objectName := fmt.Sprintf("audit/%s/%d_%d.json",
			action, userID, time.Now().UnixNano())

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err = s.client.PutObject(ctx, s.bucket, objectName,
			bytes.NewReader(data), int64(len(data)),
			minio.PutObjectOptions{ContentType: "application/json"})
		if err != nil {
			log.Printf("[S3] put object %q failed: %v", objectName, err)
			return
		}
		log.Printf("[S3] audit object written: %s", objectName)
	}()
}

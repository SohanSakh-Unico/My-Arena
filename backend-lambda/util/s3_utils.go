package util

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"io"
	"os"
	"time"
)

func GetPresignedURL(ctx context.Context, bucket string, key string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("unable to load SDK config: %v", err)
	}
	client := s3.NewFromConfig(cfg)
	if client == nil {
		return "", fmt.Errorf("unable to create S3 client")
	}

	presignClient := s3.NewPresignClient(client)

	request, err := presignClient.PresignPutObject(ctx,
		&s3.PutObjectInput{
			Bucket: &bucket,
			Key:    &key,
		},
		s3.WithPresignExpires(time.Hour),
	)
	if err != nil {
		return "", fmt.Errorf("couldn't get presigned URL: %v", err)
	}

	return request.URL, nil
}

func GetUserProfileKey(userId string) string {
	return fmt.Sprintf("user-pictures/%s", userId)
}

func GetAssetBucketName() string {
	return os.Getenv("ASSETS_BUCKET")
}

func GetUserPicture(ctx context.Context, userId string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("unable to load SDK config: %v", err)
	}
	s3Client := s3.NewFromConfig(cfg)
	s3PreClient := s3.NewPresignClient(s3Client)
	bucket := GetAssetBucketName()
	if bucket == "" {
		return "", fmt.Errorf("ASSETS_BUCKET environment variable not set")
	}
	key := GetUserProfileKey(userId)

	_, err = s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NotFound" || apiErr.ErrorCode() == "404" || apiErr.ErrorCode() == "NoSuchKey") {
			return "", nil
		}
		return "", fmt.Errorf("failed to check if object exists: %w", err)
	}

	res, err := s3PreClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(time.Hour))
	if err != nil {
		return "", fmt.Errorf("failed to get presigned URL: %w", err)
	}
	return res.URL, nil
}

// StoreMetadataAndGetUploadURL stores metadata as JSON in S3 and returns a presigned URL for uploading binary content
// M is a generic type representing the metadata
// The metadata is stored at "/uploads/<uuid>.json" and the binary content will be uploaded to "/uploads/<uuid>.bin"
// Returns the UUID and presigned URL for binary upload
func StoreMetadataAndGetUploadURL[M any](ctx context.Context, metadata M) (*types.UUID, string, error) {
	// Generate a random UUID
	id := uuid.New()

	// Create key paths
	jsonKey := fmt.Sprintf("uploads/%s.json", id)
	binaryKey := fmt.Sprintf("uploads/%s.bin", id)

	// Get S3 client
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("unable to load SDK config: %v", err)
	}
	s3Client := s3.NewFromConfig(cfg)

	// Get bucket name
	bucket := GetAssetBucketName()
	if bucket == "" {
		return nil, "", fmt.Errorf("ASSETS_BUCKET environment variable not set")
	}

	// Serialize metadata to JSON
	jsonData, err := json.Marshal(metadata)
	if err != nil {
		return nil, "", fmt.Errorf("failed to serialize metadata to JSON: %w", err)
	}

	// Upload JSON to S3
	_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(jsonKey),
		Body:        bytes.NewReader(jsonData),
		ContentType: aws.String("application/json"),
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to upload metadata to S3: %w", err)
	}

	// Create presigned URL for binary upload
	presignClient := s3.NewPresignClient(s3Client)
	request, err := presignClient.PresignPutObject(ctx,
		&s3.PutObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(binaryKey),
		},
		s3.WithPresignExpires(time.Hour),
	)
	if err != nil {
		return nil, "", fmt.Errorf("couldn't get presigned URL: %v", err)
	}

	return &id, request.URL, nil
}

// GetMetadataAndDownloadURL retrieves metadata from S3 and returns a presigned URL for downloading binary content
// M is a generic type representing the metadata
// The metadata is retrieved from "/uploads/<uuid>.json" and the binary content can be downloaded from "/uploads/<uuid>.bin"
// Returns the deserialized metadata and presigned URL for binary download
func GetMetadataAndDownloadURL[M any](ctx context.Context, id string) (M, string, error) {
	var metadata M

	// Create key paths
	jsonKey := fmt.Sprintf("uploads/%s.json", id)
	binaryKey := fmt.Sprintf("uploads/%s.bin", id)

	// Get S3 client
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return metadata, "", fmt.Errorf("unable to load SDK config: %v", err)
	}
	s3Client := s3.NewFromConfig(cfg)

	// Get bucket name
	bucket := GetAssetBucketName()
	if bucket == "" {
		return metadata, "", fmt.Errorf("ASSETS_BUCKET environment variable not set")
	}

	// Check if JSON file exists
	_, err = s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(jsonKey),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NotFound" || apiErr.ErrorCode() == "404" || apiErr.ErrorCode() == "NoSuchKey") {
			return metadata, "", fmt.Errorf("metadata file not found: %s", jsonKey)
		}
		return metadata, "", fmt.Errorf("failed to check if metadata exists: %w", err)
	}

	// Get JSON file from S3
	resp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(jsonKey),
	})
	if err != nil {
		return metadata, "", fmt.Errorf("failed to get metadata from S3: %w", err)
	}
	defer resp.Body.Close()

	// Read and deserialize JSON
	jsonData, err := io.ReadAll(resp.Body)
	if err != nil {
		return metadata, "", fmt.Errorf("failed to read metadata from S3: %w", err)
	}

	err = json.Unmarshal(jsonData, &metadata)
	if err != nil {
		return metadata, "", fmt.Errorf("failed to deserialize metadata from JSON: %w", err)
	}

	// Create presigned URL for binary download
	presignClient := s3.NewPresignClient(s3Client)
	request, err := presignClient.PresignGetObject(ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(binaryKey),
		},
		s3.WithPresignExpires(time.Hour),
	)
	if err != nil {
		return metadata, "", fmt.Errorf("couldn't get presigned URL: %v", err)
	}

	return metadata, request.URL, nil
}

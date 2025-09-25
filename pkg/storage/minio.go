package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	minio "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	defaultTimeout = 30 * time.Second
)

func ConnectMinio(cfg *config.Env) (*minio.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("configuration cannot be nil")
	}

	if cfg.StorageHost == "" || cfg.StoragePort == "" {
		return nil, fmt.Errorf("storage host and port are required")
	}
	if cfg.StorageAccessKey == "" || cfg.StorageSecretKey == "" {
		return nil, fmt.Errorf("storage access key and secret key are required")
	}

	endpoint := fmt.Sprintf("%s:%s", cfg.StorageHost, cfg.StoragePort)
	opts := &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.StorageAccessKey, cfg.StorageSecretKey, ""),
		Secure: cfg.StorageUseSSL,
	}

	minioClient, err := minio.New(endpoint, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err = minioClient.ListBuckets(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to minio: %w", err)
	}

	return minioClient, nil
}

func (pkg *Storage) Upload(bucketName, objectPath, objectName string) (string, error) {
	if pkg.MinioClient == nil {
		return "", fmt.Errorf("minio client is not initialized")
	}

	if bucketName == "" {
		return "", fmt.Errorf("bucket name cannot be empty")
	}
	if objectPath == "" {
		return "", fmt.Errorf("object path cannot be empty")
	}
	if objectName == "" {
		objectName = filepath.Base(objectPath)
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err := pkg.MinioClient.FPutObject(ctx, bucketName, objectName, objectPath, minio.PutObjectOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	url := fmt.Sprintf("https://%s/%s/%s", pkg.config.StorageHost, bucketName, objectName)
	if !pkg.config.StorageUseSSL {
		url = fmt.Sprintf("http://%s/%s/%s", pkg.config.StorageHost, bucketName, objectName)
	}

	return url, nil
}

func (pkg *Storage) Close() error {
	return nil
}

func (pkg *Storage) CreateBucket(bucketName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err := pkg.MinioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	if err != nil {
		return fmt.Errorf("failed to create bucket: %w", err)
	}
	return nil
}

func (pkg *Storage) BucketExists(bucketName string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	exists, err := pkg.MinioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return false, fmt.Errorf("failed to check bucket existence: %w", err)
	}
	return exists, nil
}

func (pkg *Storage) RemoveBucket(bucketName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err := pkg.MinioClient.RemoveBucket(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("failed to remove bucket: %w", err)
	}
	return nil
}

func (pkg *Storage) Download(bucketName, objectName, filePath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err := pkg.MinioClient.FGetObject(ctx, bucketName, objectName, filePath, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	return nil
}

func (pkg *Storage) isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "The specified key does not exist") ||
		strings.Contains(err.Error(), "NoSuchKey") ||
		strings.Contains(err.Error(), "404") ||
		strings.Contains(err.Error(), "not found")
}

func (pkg *Storage) SafeDownload(bucketName, objectName, filePath string) error {
	exists, err := pkg.BucketExists(bucketName)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("bucket %s does not exist", bucketName)
	}

	_, err = pkg.GetObjectInfo(bucketName, objectName)
	if err != nil {
		if pkg.isNotFoundError(err) {
			return fmt.Errorf("object %s not found in bucket %s", objectName, bucketName)
		}
		return err
	}

	return pkg.Download(bucketName, objectName, filePath)
}

func (pkg *Storage) UploadFromStream(bucketName, objectName string, reader io.Reader, size int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err := pkg.MinioClient.PutObject(ctx, bucketName, objectName, reader, size, minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to upload from stream: %w", err)
	}
	return nil
}

func (pkg *Storage) DeleteObject(bucketName, objectName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err := pkg.MinioClient.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}
	return nil
}

func (pkg *Storage) GeneratePresignedURL(bucketName, objectName string, expiry time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	url, err := pkg.MinioClient.PresignedGetObject(ctx, bucketName, objectName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url.String(), nil
}

func (pkg *Storage) GeneratePresignedPutURL(bucketName, objectName string, expiry time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	url, err := pkg.MinioClient.PresignedPutObject(ctx, bucketName, objectName, expiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned PUT URL: %w", err)
	}
	return url.String(), nil
}

func (pkg *Storage) ListObjects(bucketName, prefix string, recursive bool) <-chan minio.ObjectInfo {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	return pkg.MinioClient.ListObjects(ctx, bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: recursive,
	})
}

func (pkg *Storage) GetObjectInfo(bucketName, objectName string) (minio.ObjectInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	info, err := pkg.MinioClient.StatObject(ctx, bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		return minio.ObjectInfo{}, fmt.Errorf("failed to get object info: %w", err)
	}
	return info, nil
}

func (pkg *Storage) SetBucketPolicy(bucketName, policy string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err := pkg.MinioClient.SetBucketPolicy(ctx, bucketName, policy)
	if err != nil {
		return fmt.Errorf("failed to set bucket policy: %w", err)
	}
	return nil
}

func (pkg *Storage) GetBucketPolicy(bucketName string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	policy, err := pkg.MinioClient.GetBucketPolicy(ctx, bucketName)
	if err != nil {
		return "", fmt.Errorf("failed to get bucket policy: %w", err)
	}
	return policy, nil
}

func (pkg *Storage) CopyObject(srcBucket, srcObject, destBucket, destObject string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	srcOpts := minio.CopySrcOptions{
		Bucket: srcBucket,
		Object: srcObject,
	}
	dstOpts := minio.CopyDestOptions{
		Bucket: destBucket,
		Object: destObject,
	}

	_, err := pkg.MinioClient.CopyObject(ctx, dstOpts, srcOpts)
	if err != nil {
		return fmt.Errorf("failed to copy object: %w", err)
	}
	return nil
}

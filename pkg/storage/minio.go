package storage

import (
	"context"
	"fmt"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func ConnectMinio(cfg *config.Env) (minioClient *minio.Client, err error) {
	minioClient, err = minio.New(fmt.Sprintf("%s:%s", cfg.StorageHost, cfg.StoragePort), &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.StorageAccessKey, cfg.StorageSecretKey, ""),
		Secure: cfg.StorageUseSSL,
	})
	if err != nil {
		return
	}
	return
}

func (s *Storage) MinioUpload(bucketName string, objectPath string, objectName string) (url string, err error) {
	_, err = s.MinioClient.FPutObject(context.TODO(), bucketName, objectName, objectPath, minio.PutObjectOptions{})
	if err != nil {
		return
	}
	return
}

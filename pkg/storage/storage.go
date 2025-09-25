package storage

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	minio "github.com/minio/minio-go/v7"
)

type Storage struct {
	config      *config.Env
	MinioClient *minio.Client
}

func NewStorage(cfg *config.Env, minioClient *minio.Client) *Storage {
	return &Storage{
		config:      cfg,
		MinioClient: minioClient,
	}
}

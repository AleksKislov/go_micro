package services

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
	minioClient *minio.Client
	bucketName  string
}

var integrationService *IntegrationService

// GetIntegrationService возвращает singleton IntegrationService
func GetIntegrationService() (*IntegrationService, error) {
	if integrationService == nil {
		endpoint := "minio:9000"
		accessKeyID := "minioadmin"
		secretAccessKey := "minioadmin"
		useSSL := false

		minioClient, err := minio.New(endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
			Secure: useSSL,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
		}

		integrationService = &IntegrationService{
			minioClient: minioClient,
			bucketName:  "user-backups",
		}

		// Создаем bucket если не существует
		if err := integrationService.createBucketIfNotExists(); err != nil {
			log.Printf("Warning: could not create bucket: %v", err)
		}
	}
	return integrationService, nil
}

func (s *IntegrationService) createBucketIfNotExists() error {
	ctx := context.Background()
	exists, err := s.minioClient.BucketExists(ctx, s.bucketName)
	if err != nil {
		return err
	}

	if !exists {
		err = s.minioClient.MakeBucket(ctx, s.bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
		log.Printf("Bucket %s created successfully", s.bucketName)
	}
	return nil
}

// UploadFile загружает файл в MinIO
func (s *IntegrationService) UploadFile(objectName string, reader io.Reader, objectSize int64, contentType string) error {
	ctx := context.Background()
	_, err := s.minioClient.PutObject(ctx, s.bucketName, objectName, reader, objectSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	log.Printf("File %s uploaded successfully", objectName)
	return nil
}

// DownloadFile скачивает файл из MinIO
func (s *IntegrationService) DownloadFile(objectName string) (*minio.Object, error) {
	ctx := context.Background()
	object, err := s.minioClient.GetObject(ctx, s.bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	return object, nil
}

// ListFiles возвращает список файлов в bucket
func (s *IntegrationService) ListFiles() ([]string, error) {
	ctx := context.Background()
	objectCh := s.minioClient.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{
		Recursive: true,
	})

	var files []string
	for object := range objectCh {
		if object.Err != nil {
			return nil, object.Err
		}
		files = append(files, object.Key)
	}

	return files, nil
}

// DeleteFile удаляет файл из MinIO
func (s *IntegrationService) DeleteFile(objectName string) error {
	ctx := context.Background()
	err := s.minioClient.RemoveObject(ctx, s.bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	log.Printf("File %s deleted successfully", objectName)
	return nil
}

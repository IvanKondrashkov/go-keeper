package s3

import (
	serverCfg "github.com/IvanKondrashkov/go-keeper/internal/config/server"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Repository реализует PostgreSQL хранилище для сервиса хранения данных в S3 Yandex Cloud
type S3Repository struct {
	bucket     string              // Бакет
	uploader   *manager.Uploader   // Менеджер загрузки
	downloader *manager.Downloader // Менеджер скачивания
	s3Client   *s3.Client          // Клиент
}

// NewS3Repository создает новый экземпляр S3 Yandex Cloud хранилища
// Возвращает инициализированный S3Repository или ошибку
func NewS3Repository() (*S3Repository, error) {
	cfg := aws.Config{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(serverCfg.AwsEndpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(serverCfg.AwsID, serverCfg.AwsKey, ""),
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	return &S3Repository{
		bucket:     serverCfg.AwsBucket,
		uploader:   manager.NewUploader(s3Client),
		downloader: manager.NewDownloader(s3Client),
		s3Client:   s3Client,
	}, nil
}

package s3

import (
	"bytes"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

// StoreBinaryData сохраняет данные пользователя, сохранение в S3 Yandex Cloud
// Принимает:
// - ctx: контекст с информацией о пользователе
// - data: массив байт
// Возвращает:
// - objectKey записи или ошибку если возникли проблемы при сохранении данных
func (s *S3Repository) StoreBinaryData(ctx context.Context, data []byte) (string, error) {
	objectKey := uuid.New().String()

	_, err := s.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
		Body:   bytes.NewReader(data),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}
	return objectKey, nil
}

// GetBinaryData получает данные пользователя, получение данных из S3 Yandex Cloud
// Принимает:
// - ctx: контекст с информацией о пользователе
// - objectKey: ключ записи
// Возвращает:
// - массив байт или ошибку, если данных не обнаружено или возникли проблемы при получении данных
func (s *S3Repository) GetBinaryData(ctx context.Context, objectKey string) ([]byte, error) {
	result, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to download from S3: %w", err)
	}
	defer result.Body.Close()

	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(result.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read object body: %w", err)
	}
	return buf.Bytes(), nil
}

// DeleteBinaryData удаляет данные пользователя, удаление данных из S3 Yandex Cloud
// Принимает:
// - ctx: контекст с информацией о пользователе
// - objectKey: ключ записи
// Возвращает:
// - ошибку, если возникли проблемы при удалении данных
func (s *S3Repository) DeleteBinaryData(ctx context.Context, objectKey string) error {
	_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object from S3: %w", err)
	}
	return nil
}

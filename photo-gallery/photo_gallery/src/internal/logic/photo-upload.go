package logic

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"photo-gallery/src/internal/common/model"
)

func (photoLogic *Logic) NotifyResult(notificationData model.Notification) string {
	// A disconnected browser must not cancel the notification for an upload already saved.
	requestContext, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if operationError := photoLogic.Notify(requestContext, notificationData); operationError != nil {
		log.Printf("notify photo=%s: %v", notificationData.PhotoID, operationError)
		return "failed"
	}
	return "accepted"
}
func (photoLogic *Logic) PhotoUpload(requestContext context.Context, title, description, contentType, fileExtension string, data []byte) (model.Photo, error) {
	var idBytes [16]byte
	if _, operationError := rand.Read(idBytes[:]); operationError != nil {
		return model.Photo{}, fmt.Errorf("create photo ID: %w", operationError)
	}
	id := hex.EncodeToString(idBytes[:])
	key := photoLogic.objectKey(id + fileExtension)

	requestContext, cancel := context.WithTimeout(requestContext, 25*time.Second)
	defer cancel()
	_, operationError := photoLogic.Objects.PutObject(requestContext, &s3.PutObjectInput{Bucket: aws.String(photoLogic.Bucket), Key: aws.String(key), Body: bytes.NewReader(data), ContentType: aws.String(contentType), CacheControl: aws.String("public,max-age=300")})
	if operationError != nil {
		log.Printf("put object photo=%s: %v", id, operationError)
		return model.Photo{}, fmt.Errorf("Không lưu được ảnh lên S3.: %w", operationError)
	}
	item := model.Photo{ID: id, Title: title, Description: description, S3Key: key, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	record, operationError := attributevalue.MarshalMap(item)
	if operationError == nil {
		_, operationError = photoLogic.Metadata.PutItem(requestContext, &dynamodb.PutItemInput{TableName: aws.String(photoLogic.Table), Item: record})
	}
	if operationError != nil {
		log.Printf("put metadata photo=%s: %v", id, operationError)
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, cleanupErr := photoLogic.Objects.DeleteObject(cleanupCtx, &s3.DeleteObjectInput{Bucket: aws.String(photoLogic.Bucket), Key: aws.String(key)})
		cleanupCancel()
		if cleanupErr != nil {
			log.Printf("manual cleanup required key=%s: %v", key, cleanupErr)
		}
		return model.Photo{}, fmt.Errorf("Không lưu được metadata; đã thử dọn ảnh vừa upload. Kiểm tra log nếu dọn thất bại.: %w", operationError)
	}
	item.URL = photoLogic.PhotoURL(item.S3Key)
	return item, nil
}

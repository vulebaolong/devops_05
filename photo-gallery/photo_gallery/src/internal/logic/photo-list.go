package logic

import (
	"context"
	"fmt"
	"log"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"photo-gallery/src/internal/common/model"
)

func (photoLogic *Logic) PhotoList(requestContext context.Context) ([]model.Photo, error) {
	photos := []model.Photo{}
	var cursor map[string]types.AttributeValue
	for {
		scanResult, operationError := photoLogic.Metadata.Scan(requestContext, &dynamodb.ScanInput{TableName: aws.String(photoLogic.Table), ExclusiveStartKey: cursor, ConsistentRead: aws.Bool(true)})
		if operationError != nil {
			log.Printf("scan: %v", operationError)
			return nil, fmt.Errorf("Không đọc được metadata. Kiểm tra quyền DynamoDB và tên table.: %w", operationError)
		}
		var page []model.Photo
		if operationError = attributevalue.UnmarshalListOfMaps(scanResult.Items, &page); operationError != nil {
			return nil, fmt.Errorf("Metadata không hợp lệ.: %w", operationError)
		}
		photos = append(photos, page...)
		cursor = scanResult.LastEvaluatedKey
		if len(cursor) == 0 {
			break
		}
	}
	for photoIndex := range photos {
		photos[photoIndex].URL = photoLogic.PhotoURL(photos[photoIndex].S3Key)
	}
	sort.Slice(photos, func(photoIndex, otherPhotoIndex int) bool {
		return photos[photoIndex].CreatedAt > photos[otherPhotoIndex].CreatedAt
	})
	return photos, nil
}

package model

type Photo struct {
	ID          string `json:"id" dynamodbav:"id"`
	Title       string `json:"title" dynamodbav:"title"`
	Description string `json:"description" dynamodbav:"description"`
	S3Key       string `json:"s3_key" dynamodbav:"s3_key"`
	CreatedAt   string `json:"created_at" dynamodbav:"created_at"`
	URL         string `json:"url" dynamodbav:"-"`
}
type Notification struct {
	Email       string `json:"email"`
	Status      string `json:"status"`
	PhotoID     string `json:"photo_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

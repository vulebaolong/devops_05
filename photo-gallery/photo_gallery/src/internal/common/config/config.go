package config

import (
	"log"
	"net/url"
	"os"
	"strings"
)

func required(name string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" || strings.Contains(value, "REPLACE") {
		log.Fatalf("Set %s in .env", name)
	}
	return value
}

type Config struct {
	Region, NotifyURL, CDN, Bucket, Table, Folder, Addr string
}

func Load() Config {
	settings := Config{Region: required("AWS_REGION"), NotifyURL: required("NOTIFY_URL"), CDN: strings.TrimRight(required("CLOUDFRONT_URL"), "/"), Bucket: required("S3_BUCKET"), Table: required("DYNAMODB_TABLE"), Folder: os.Getenv("S3_FOLDER"), Addr: os.Getenv("LISTEN_ADDR")}
	parsed, operationError := url.Parse(settings.NotifyURL)
	if operationError != nil || parsed.Scheme != "https" || parsed.Host == "" {
		log.Fatal("NOTIFY_URL must be HTTPS")
	}
	if settings.Addr == "" {
		settings.Addr = "127.0.0.1:8080"
	}
	return settings
}

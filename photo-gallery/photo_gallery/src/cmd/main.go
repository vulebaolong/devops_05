package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	appconfig "photo-gallery/src/internal/common/config"
	"photo-gallery/src/internal/common/middleware"
	"photo-gallery/src/internal/common/notification"
	"photo-gallery/src/internal/controller"
	"photo-gallery/src/internal/logic"
	"photo-gallery/web"
)

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.Ldate | log.Ltime | log.LUTC | log.Lmicroseconds)
	settings := appconfig.Load()
	awsConfig, operationError := config.LoadDefaultConfig(context.Background(), config.WithRegion(settings.Region))
	if operationError != nil {
		log.Fatal(operationError)
	}
	photoLogic := &logic.Logic{Objects: s3.NewFromConfig(awsConfig), Metadata: dynamodb.NewFromConfig(awsConfig), Bucket: settings.Bucket, Table: settings.Table, CDN: settings.CDN, Folder: settings.Folder, Notify: notification.NewSignedNotifier(awsConfig, settings.NotifyURL)}
	api := &controller.Controller{Logic: photoLogic}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(responseWriter http.ResponseWriter, request *http.Request) {
		content, _ := web.Content.ReadFile("index.html")
		responseWriter.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = responseWriter.Write(content)
	})
	mux.HandleFunc("GET /healthz", func(responseWriter http.ResponseWriter, request *http.Request) {
		_, _ = responseWriter.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/photos", api.PhotoList)
	mux.HandleFunc("POST /api/photos", api.PhotoUpload)
	server := &http.Server{Addr: settings.Addr, Handler: middleware.LogAPI(mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 50 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Photo Gallery listening on %s", settings.Addr)
	log.Fatal(server.ListenAndServe())
}

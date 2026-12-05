package controller

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"photo-gallery/src/internal/common/model"
	"photo-gallery/src/internal/common/response"
)

const maxImage = 5 << 20

func (photoController *Controller) PhotoUpload(responseWriter http.ResponseWriter, request *http.Request) {
	notificationData, operationError := parsePhotoUploadForm(responseWriter, request)
	if operationError != nil {
		response.Error(responseWriter, 400, operationError.Error(), nil, operationError)
		return
	}
	defer request.MultipartForm.RemoveAll()

	data, contentType, fileExtension, operationError := validatePhotoUpload(request, notificationData.Title, notificationData.Description)
	if operationError != nil {
		notificationResult := photoController.Logic.NotifyResult(notificationData)
		response.Error(
			responseWriter,
			400,
			operationError.Error(),
			map[string]string{
				"upload":       "failed",
				"notification": notificationResult,
			}, operationError)
		return
	}
	item, operationError := photoController.Logic.PhotoUpload(request.Context(), notificationData.Title, notificationData.Description, contentType, fileExtension, data)
	if operationError != nil {
		notificationResult := photoController.Logic.NotifyResult(notificationData)
		response.Error(
			responseWriter,
			502,
			"Không lưu được ảnh hoặc metadata. Kiểm tra log server.",
			map[string]string{
				"upload":       "failed",
				"notification": notificationResult,
			}, operationError)
		return
	}
	notificationData.PhotoID = item.ID
	notificationData.Status = "success"

	delivery := photoController.Logic.NotifyResult(notificationData)

	response.Success(
		responseWriter,
		201,
		map[string]any{
			"upload":       "success",
			"notification": delivery,
			"photo":        item,
		})
}

func parsePhotoUploadForm(responseWriter http.ResponseWriter, request *http.Request) (model.Notification, error) {
	request.Body = http.MaxBytesReader(responseWriter, request.Body, maxImage+(1<<20))
	if operationError := request.ParseMultipartForm(maxImage); operationError != nil {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
		return model.Notification{}, errors.New("Form không hợp lệ hoặc quá lớn. Ảnh tối đa 5 MiB.")
	}
	return model.Notification{
		Email:       strings.TrimSpace(request.FormValue("email")),
		Title:       strings.TrimSpace(request.FormValue("title")),
		Description: strings.TrimSpace(request.FormValue("description")),
		Status:      "failed",
	}, nil
}

func validatePhotoUpload(request *http.Request, title, description string) ([]byte, string, string, error) {
	if title == "" || len(title) > 200 || len(description) > 1000 {
		return nil, "", "", errors.New("Tiêu đề bắt buộc, tối đa 200 byte; mô tả tối đa 1000 byte.")
	}
	file, _, operationError := request.FormFile("photo")
	if operationError != nil {
		return nil, "", "", errors.New("Chưa chọn ảnh.")
	}
	defer file.Close()
	data, operationError := io.ReadAll(io.LimitReader(file, maxImage+1))
	if operationError != nil || len(data) == 0 || len(data) > maxImage {
		return nil, "", "", errors.New("Ảnh rỗng, không đọc được hoặc quá 5 MiB.")
	}
	contentType := http.DetectContentType(data)
	fileExtension := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[contentType]
	if fileExtension == "" {
		return nil, "", "", errors.New("Chỉ nhận ảnh JPEG, PNG hoặc WebP.")
	}
	return data, contentType, fileExtension, nil
}

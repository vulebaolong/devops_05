package controller

import (
	"context"
	"net/http"
	"photo-gallery/src/internal/common/response"
	"time"
)

func (photoController *Controller) PhotoList(responseWriter http.ResponseWriter, request *http.Request) {
	requestContext, cancel := context.WithTimeout(request.Context(), 15*time.Second)
	defer cancel()

	photos, operationError := photoController.Logic.PhotoList(requestContext)
	if operationError != nil {
		response.Error(
			responseWriter,
			502,
			"Không đọc được metadata. Kiểm tra log server.",
			nil,
			operationError,
		)
		return
	}

	response.Success(
		responseWriter,
		200,
		photos,
	)
}

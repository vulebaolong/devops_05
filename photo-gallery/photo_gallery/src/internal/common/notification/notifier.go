package notification

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"

	"photo-gallery/src/internal/common/model"
)

func NewSignedNotifier(awsConfig aws.Config, endpoint string) func(context.Context, model.Notification) error {
	client := &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return func(requestContext context.Context, notificationData model.Notification) error {
		body, operationError := json.Marshal(notificationData)
		if operationError != nil {
			return operationError
		}
		request, operationError := http.NewRequestWithContext(requestContext, "POST", endpoint, bytes.NewReader(body))
		if operationError != nil {
			return operationError
		}
		request.Header.Set("Content-Type", "application/json")
		credentials, operationError := awsConfig.Credentials.Retrieve(requestContext)
		if operationError != nil {
			return operationError
		}
		hash := sha256.Sum256(body)
		if operationError = v4.NewSigner().SignHTTP(requestContext, credentials, request, hex.EncodeToString(hash[:]), "execute-api", awsConfig.Region, time.Now()); operationError != nil {
			return operationError
		}
		response, operationError := client.Do(request)
		if operationError != nil {
			return operationError
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("notification API HTTP %d", response.StatusCode)
		}
		return nil
	}
}

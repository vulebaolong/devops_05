package logic

import (
	"context"
	"net/url"
	"strings"

	"photo-gallery/src/internal/common/model"
	"photo-gallery/src/internal/common/repository"
)

type Logic struct {
	Objects                    repository.ObjectStore
	Metadata                   repository.MetadataStore
	Bucket, Table, CDN, Folder string
	Notify                     func(context.Context, model.Notification) error
}

// Metadata nhập tay có thể chỉ chứa tên file; metadata do app tạo chứa đầy đủ S3 key.
func (photoLogic *Logic) objectKey(name string) string {
	name = strings.TrimLeft(name, "/")
	if strings.Contains(name, "/") {
		return name // Đã có folder: giữ nguyên, không thêm photos lần nữa.
	}
	folder := strings.Trim(strings.TrimSpace(photoLogic.Folder), "/")
	if folder == "" {
		folder = "photos"
	}
	return folder + "/" + name
}

func (photoLogic *Logic) PhotoURL(key string) string {
	path := url.URL{Path: "/" + photoLogic.objectKey(key)}
	return strings.TrimRight(photoLogic.CDN, "/") + path.EscapedPath()
}

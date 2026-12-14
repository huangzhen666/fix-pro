package media

import (
	"errors"
	"mime/multipart"
	"net/http"

	"github.com/fixpro/server/internal/platform/httpx"
)

const (
	MaxAvatarBytes = 1 << 20
	MaxImageBytes  = 3 << 20
	MaxVideoBytes  = 20 << 20
)

func uploadLimit(purpose string, imageOnly bool) int64 {
	if purpose == "CUSTOMER_AVATAR" || purpose == "WORKER_AVATAR" {
		return MaxAvatarBytes
	}
	if imageOnly {
		return MaxImageBytes
	}
	return MaxVideoBytes
}

func uploadSizeError(limit int64) error {
	message := "图片单张不能超过 3 MB"
	switch limit {
	case MaxAvatarBytes:
		message = "头像不能超过 1 MB"
	case MaxVideoBytes:
		message = "视频单个不能超过 20 MB，请剪短后重试"
	}
	return httpx.E("MEDIA_SIZE_EXCEEDED", message, http.StatusRequestEntityTooLarge)
}

// ReadUpload limits the multipart body before parsing. The caller removes the
// parsed form after the file has been consumed.
func ReadUpload(w http.ResponseWriter, r *http.Request, limit int64) (*multipart.FileHeader, error) {
	const multipartOverhead = 64 << 10
	r.Body = http.MaxBytesReader(w, r.Body, limit+multipartOverhead)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) || errors.Is(err, multipart.ErrMessageTooLarge) {
			if limit == MaxVideoBytes {
				return nil, httpx.E("MEDIA_SIZE_EXCEEDED", "图片单张不能超过 3 MB，视频单个不能超过 20 MB", http.StatusRequestEntityTooLarge)
			}
			return nil, uploadSizeError(limit)
		}
		return nil, httpx.E("VALIDATION_ERROR", "上传文件格式错误，请重新选择", http.StatusBadRequest)
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		_ = r.MultipartForm.RemoveAll()
		return nil, httpx.E("MEDIA_NOT_FOUND", "请选择文件", http.StatusBadRequest)
	}
	_ = file.Close()
	return header, nil
}

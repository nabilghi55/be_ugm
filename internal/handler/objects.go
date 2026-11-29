package handler

import (
	"net/http"
	"strings"

	"samplegadai-backend/internal/storage"
	"samplegadai-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const (
	maxObjectSize = 10 << 20
	// Pawn statement / item videos; Telegram's bot upload limit is 50 MB, so keep within it.
	maxVideoSize = 50 << 20
)

var objectContentTypes = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/webp": true, "application/pdf": true,
	"video/mp4": true, "video/quicktime": true, "video/webm": true, "video/3gpp": true,
}

// ObjectHandler serves the signed URLs issued by storage.DiskStorage. Access is granted by the URL's
// signature (like an S3 presigned URL), not by the login token.
type ObjectHandler struct {
	store *storage.DiskStorage
}

func NewObjectHandler(store *storage.DiskStorage) *ObjectHandler {
	return &ObjectHandler{store: store}
}

func (o *ObjectHandler) objectKey(c *gin.Context) string {
	return strings.TrimPrefix(c.Param("key"), "/")
}

func (o *ObjectHandler) Upload(c *gin.Context) {
	path, err := o.store.Verify("PUT", o.objectKey(c), c.Query("exp"), c.Query("sig"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusForbidden, err.Error(), nil)
		return
	}
	contentType := strings.TrimSpace(strings.Split(c.GetHeader("Content-Type"), ";")[0])
	if !objectContentTypes[contentType] {
		utils.ErrorResponse(c, http.StatusUnsupportedMediaType, "File harus berupa foto (jpg/png/webp), pdf, atau video (mp4/mov/webm/3gp)", nil)
		return
	}
	limit, limitText := int64(maxObjectSize), "10 MB"
	if strings.HasPrefix(contentType, "video/") {
		limit, limitText = maxVideoSize, "50 MB"
	}
	if c.Request.ContentLength > limit {
		utils.ErrorResponse(c, http.StatusRequestEntityTooLarge, "Ukuran file maksimal "+limitText, nil)
		return
	}

	body := http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	if err := o.store.Save(path, body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Gagal menyimpan file", err.Error())
		return
	}
	c.Status(http.StatusOK)
}

func (o *ObjectHandler) View(c *gin.Context) {
	path, err := o.store.Verify("GET", o.objectKey(c), c.Query("exp"), c.Query("sig"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusForbidden, err.Error(), nil)
		return
	}
	c.Header("Cache-Control", "private, max-age=1800")
	c.File(path)
}

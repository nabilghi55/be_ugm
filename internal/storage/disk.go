package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// DiskStorage keeps objects under <UploadDir>/objects and mimics presigned URLs: each URL points back to
// this API (/api/v1/storage/objects/<key>) and carries an expiry plus an HMAC signature, so the browser can
// PUT or <img src> it without an auth header while nobody can forge a link.
type DiskStorage struct {
	root   string
	secret []byte
}

const objectURLPrefix = "/api/v1/storage/objects/"

// Keys look like "ktp/1730000000_ab12cd34.jpg" (see Service.GeneratePresignedUpload).
var objectKeyPattern = regexp.MustCompile(`^[a-z0-9-]+/[A-Za-z0-9_-]+\.(jpg|jpeg|png|webp|pdf|mp4|mov|webm|3gp)$`)

func NewDiskStorage(uploadDir, secret string) *DiskStorage {
	return &DiskStorage{root: filepath.Join(uploadDir, "objects"), secret: []byte(secret)}
}

func (d *DiskStorage) sign(method, key string, exp int64) string {
	mac := hmac.New(sha256.New, d.secret)
	fmt.Fprintf(mac, "%s\n%s\n%d", method, key, exp)
	return hex.EncodeToString(mac.Sum(nil))
}

func (d *DiskStorage) signedURL(method, key string, expiresMinutes int) (string, error) {
	if !objectKeyPattern.MatchString(key) {
		return "", errors.New("invalid object key")
	}
	exp := time.Now().Add(time.Duration(expiresMinutes) * time.Minute).Unix()
	return fmt.Sprintf("%s%s?exp=%d&sig=%s", objectURLPrefix, key, exp, d.sign(method, key, exp)), nil
}

func (d *DiskStorage) GeneratePresignedUploadURL(_ context.Context, objectKey string, expiresMinutes int) (string, error) {
	return d.signedURL("PUT", objectKey, expiresMinutes)
}

func (d *DiskStorage) GeneratePresignedViewURL(_ context.Context, objectKey string, expiresMinutes int) (string, error) {
	if objectKey == "" {
		return "", nil
	}
	return d.signedURL("GET", objectKey, expiresMinutes)
}

// Verify checks a signed URL's key, expiry and signature and returns the file path it refers to.
func (d *DiskStorage) Verify(method, key, expStr, sig string) (string, error) {
	if !objectKeyPattern.MatchString(key) {
		return "", errors.New("invalid object key")
	}
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", errors.New("link sudah kedaluwarsa")
	}
	if !hmac.Equal([]byte(sig), []byte(d.sign(method, key, exp))) {
		return "", errors.New("tanda tangan link tidak valid")
	}
	return filepath.Join(d.root, filepath.FromSlash(key)), nil
}

// Save writes the uploaded body to path (from Verify), replacing any previous object atomically.
func (d *DiskStorage) Save(path string, body io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Path returns the file on disk for a stored object key (used to forward pawn videos to Telegram).
func (d *DiskStorage) Path(key string) (string, error) {
	if !objectKeyPattern.MatchString(key) {
		return "", errors.New("invalid object key")
	}
	return filepath.Join(d.root, filepath.FromSlash(key)), nil
}

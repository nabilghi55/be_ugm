package storage

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
)

func parseSigned(t *testing.T, raw string) (key, exp, sig string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(u.Path, objectURLPrefix), u.Query().Get("exp"), u.Query().Get("sig")
}

func TestDiskStorageRoundTrip(t *testing.T) {
	d := NewDiskStorage(t.TempDir(), "secret")
	ctx := context.Background()

	put, err := d.GeneratePresignedUploadURL(ctx, "ktp/123_abc.jpg", 5)
	if err != nil {
		t.Fatal(err)
	}
	key, exp, sig := parseSigned(t, put)
	path, err := d.Verify("PUT", key, exp, sig)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Save(path, strings.NewReader("photo")); err != nil {
		t.Fatal(err)
	}

	view, _ := d.GeneratePresignedViewURL(ctx, "ktp/123_abc.jpg", 5)
	key, exp, sig = parseSigned(t, view)
	path, err = d.Verify("GET", key, exp, sig)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "photo" {
		t.Fatalf("got %q", b)
	}

	if _, err := d.Verify("PUT", key, exp, sig); err == nil {
		t.Error("view signature must not allow uploads")
	}
	if _, err := d.Verify("GET", key, "1", sig); err == nil {
		t.Error("expired link accepted")
	}
	if _, err := NewDiskStorage(t.TempDir(), "other").Verify("GET", key, exp, sig); err == nil {
		t.Error("link signed with another secret accepted")
	}
	if _, err := d.GeneratePresignedUploadURL(ctx, "../etc/passwd", 5); err == nil {
		t.Error("path traversal key accepted")
	}
}

func TestDiskStorageAcceptsSupportedVideoExtensions(t *testing.T) {
	d := NewDiskStorage(t.TempDir(), "secret")
	ctx := context.Background()
	for _, key := range []string{
		"pawn-media/video.mp4",
		"pawn-media/video.mov",
		"pawn-media/video.webm",
		"pawn-media/video.3gp",
	} {
		if _, err := d.GeneratePresignedUploadURL(ctx, key, 5); err != nil {
			t.Errorf("supported video key %q rejected: %v", key, err)
		}
	}
}

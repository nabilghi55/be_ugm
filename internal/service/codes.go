package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// generateCode membuat kode unik berformat PREFIX-YYMMDDhhmmss-XXXX.
// Sufiks acak 4 karakter mencegah bentrok bila dua data dibuat di detik yang sama
// (sebelumnya kode hanya berbasis timestamp per detik sehingga insert kedua gagal).
func generateCode(prefix string) string {
	b := make([]byte, 2)
	if _, err := rand.Read(b); err != nil {
		// fallback: nanodetik jika crypto/rand gagal
		return fmt.Sprintf("%s-%s-%04d", prefix, time.Now().Format("060102150405"), time.Now().Nanosecond()%10000)
	}
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().Format("060102150405"), strings.ToUpper(hex.EncodeToString(b)))
}

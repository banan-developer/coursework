package transport

import (
	"os"
	"path/filepath"
)

// UploadRoot allows the lab to store its files separately from existing media.
func UploadRoot() string {
	if dir := os.Getenv("UPLOAD_DIR"); dir != "" {
		return dir
	}
	return filepath.Join("web", "static", "uploads")
}

func uploadDir(kind string) string {
	return filepath.Join(UploadRoot(), kind)
}

package utils

import (
	"path/filepath"
	"runtime"
)

// TestDataPath возвращает абсолютный путь к файлу из директории internal/testdata.
func TestDataPath(file string) string {
	_, filename, _, _ := runtime.Caller(0)
	internalDir := filepath.Dir(filepath.Dir(filename))
	return filepath.Join(internalDir, "testdata", file)
}

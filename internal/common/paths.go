package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxUniqueAttempts = 10000

// CreateUniqueFile atomically creates a non-existing output file in the same directory
// as inputPath without ever overwriting an existing file.
func CreateUniqueFile(inputPath, targetFormat string) (*os.File, string, error) {
	if strings.TrimSpace(inputPath) == "" {
		return nil, "", errors.New("input path is empty")
	}
	ext := NormalizeFormat(targetFormat)
	if !IsSupported(ext) {
		return nil, "", fmt.Errorf("unsupported target format: %q", targetFormat)
	}

	dir := filepath.Dir(inputPath)
	base := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	if base == "" {
		base = "converted"
	}

	for i := 0; i < maxUniqueAttempts; i++ {
		name := fmt.Sprintf("%s.%s", base, ext)
		if i > 0 {
			name = fmt.Sprintf("%s (%d).%s", base, i, ext)
		}
		candidate := filepath.Join(dir, name)
		f, err := os.OpenFile(candidate, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return f, candidate, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", fmt.Errorf("could not allocate unique filename in %s after %d attempts", dir, maxUniqueAttempts)
}

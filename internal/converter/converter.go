package converter

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/lizzardsh/lzfc-file-converter/internal/common"
)

// Handler converts a validated source file into out.
type Handler func(src *os.File, size int64, out io.Writer) error

type pair struct {
	from string
	to   string
}

var (
	mu       sync.RWMutex
	handlers = make(map[pair]Handler)
)

// Register registers a conversion handler for a source->target format pair.
func Register(from, to string, h Handler) {
	mu.Lock()
	defer mu.Unlock()
	handlers[pair{
		from: common.NormalizeFormat(from),
		to:   common.NormalizeFormat(to),
	}] = h
}

// Lookup returns the registered handler for a format pair, if any.
func Lookup(from, to string) (Handler, bool) {
	mu.RLock()
	defer mu.RUnlock()
	h, ok := handlers[pair{
		from: common.NormalizeFormat(from),
		to:   common.NormalizeFormat(to),
	}]
	return h, ok
}

// ConvertFile converts inputPath to targetFormat in the same directory without
// overwriting existing files or modifying the original file.
func ConvertFile(inputPath, targetFormat string) (string, error) {
	srcFmt := common.FormatFromPath(inputPath)
	dstFmt := common.NormalizeFormat(targetFormat)
	if !common.CanConvert(srcFmt, dstFmt) {
		return "", fmt.Errorf("conversion from %q to %q is not supported", srcFmt, dstFmt)
	}

	h, ok := Lookup(srcFmt, dstFmt)
	if !ok {
		return "", fmt.Errorf("no converter registered for %s -> %s", srcFmt, dstFmt)
	}

	srcFile, err := os.Open(inputPath)
	if err != nil {
		return "", fmt.Errorf("open source %q: %w", inputPath, err)
	}
	defer srcFile.Close()

	info, err := srcFile.Stat()
	if err != nil {
		return "", fmt.Errorf("stat source %q: %w", inputPath, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("source %q is not a regular file", inputPath)
	}

	outFile, outPath, err := common.CreateUniqueFile(inputPath, dstFmt)
	if err != nil {
		return "", fmt.Errorf("create output file: %w", err)
	}

	convErr := h(srcFile, info.Size(), outFile)
	closeErr := outFile.Close()
	if convErr != nil {
		_ = os.Remove(outPath)
		return "", convErr
	}
	if closeErr != nil {
		_ = os.Remove(outPath)
		return "", fmt.Errorf("close output %q: %w", outPath, closeErr)
	}
	return outPath, nil
}

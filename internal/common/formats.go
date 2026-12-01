package common

import (
	"path/filepath"
	"slices"
	"strings"
)

// Category groups compatible file formats.
type Category string

const (
	CategoryImage Category = "image"
	CategoryDocs  Category = "docs"
)

var formatCategories = map[string]Category{
	"png":  CategoryImage,
	"jpg":  CategoryImage,
	"svg":  CategoryImage,
	"txt":  CategoryDocs,
	"pdf":  CategoryDocs,
	"docx": CategoryDocs,
}

var categoryTargets = map[Category][]string{
	CategoryImage: {"png", "jpg", "svg"},
	CategoryDocs:  {"txt", "pdf", "docx"},
}

// NormalizeFormat lowercases a format or extension and maps aliases (e.g. ".jpeg" -> "jpg").
func NormalizeFormat(f string) string {
	f = strings.TrimSpace(strings.ToLower(strings.TrimPrefix(strings.TrimSpace(f), ".")))
	if f == "jpeg" {
		return "jpg"
	}
	return f
}

// FormatFromPath extracts and normalizes the format from a file path's extension.
func FormatFromPath(path string) string {
	return NormalizeFormat(filepath.Ext(path))
}

// FormatCategory returns the Category for a format, or empty string if unsupported.
func FormatCategory(format string) Category {
	return formatCategories[NormalizeFormat(format)]
}

// IsSupported reports whether a format is supported by LZFC.
func IsSupported(format string) bool {
	return FormatCategory(format) != ""
}

// ValidTargets returns valid conversion target formats for srcFormat, excluding srcFormat.
func ValidTargets(srcFormat string) []string {
	src := NormalizeFormat(srcFormat)
	cat := FormatCategory(src)
	if cat == "" {
		return nil
	}
	all := categoryTargets[cat]
	out := make([]string, 0, len(all)-1)
	for _, t := range all {
		if t != src {
			out = append(out, t)
		}
	}
	return out
}

// CanConvert reports whether srcFormat can be converted to dstFormat.
func CanConvert(srcFormat, dstFormat string) bool {
	dst := NormalizeFormat(dstFormat)
	return slices.Contains(ValidTargets(srcFormat), dst)
}

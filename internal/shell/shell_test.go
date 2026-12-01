package shell

import (
	"testing"

	"github.com/lizzardsh/lzfc-file-converter/internal/common"
)

func TestSupportedExtensionsMatchCommonFormats(t *testing.T) {
	for _, ext := range SupportedExtensions {
		if !common.IsSupported(ext) {
			t.Fatalf("shell extension %q is not supported by common package", ext)
		}
	}
}

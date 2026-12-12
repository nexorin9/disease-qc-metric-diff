package attribution

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGateway_VendorNeutral(t *testing.T) {
	root := filepath.Join("..")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "vendor_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(raw)
		for _, banned := range []string{"sashabaranov/go-openai", "anthropic-sdk-go", "github.com/openai/openai-go"} {
			if strings.Contains(text, banned) {
				t.Fatalf("vendor SDK import in %s: %s", path, banned)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

package tp

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestIgnoredTainted(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "http://example.invalid/", nil)
	_, _ = os.Open(filepath.Join("/srv", r.PathValue("f")))
}

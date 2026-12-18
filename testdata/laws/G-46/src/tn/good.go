package tn

import (
	"archive/tar"
	"archive/zip"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func goodRoot(r *http.Request) {
	root, err := os.OpenRoot("/srv")
	if err != nil {
		return
	}
	defer root.Close()
	_, _ = root.Open(filepath.Join("data", r.PathValue("f")))
	_, _ = root.Open(r.URL.Path)
}

func goodRootTainted(root *os.Root, r *http.Request) {
	_, _ = root.Open(r.PathValue("f"))
}

func goodBaseTainted(root string, r *http.Request) {
	_, _ = os.Open(filepath.Join(root, filepath.Base(r.PathValue("f"))))
}

func goodBaseDynamic(root, p string) {
	_, _ = os.Open(filepath.Join(root, filepath.Base(p)))
}

func goodReadDirBase(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		_, _ = os.Open(filepath.Join(root, e.Name()))
	}
}

func goodSplitBase(root, p string) {
	_, base := filepath.Split(p)
	_, _ = os.Open(filepath.Join(root, base))
}

func goodRelGuard(root string, r *http.Request) {
	p := filepath.Join(root, r.PathValue("f"))
	candidate, err := filepath.Rel(root, p)
	if err != nil || strings.HasPrefix(candidate, "..") {
		return
	}
	_, _ = os.Open(filepath.Join(root, candidate))
}

func goodIsLocalGuard(root string, r *http.Request) {
	p := filepath.Join(root, r.PathValue("f"))
	if !filepath.IsLocal(p) {
		return
	}
	_, _ = os.Open(p)
}

func goodCleanPrefixGuard(root, userInput string) {
	full := filepath.Clean(filepath.Join(root, userInput))
	if !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return
	}
	_, _ = os.Open(full)
}

func goodConstants(root string) {
	_, _ = os.ReadFile(filepath.Join(root, "go.mod"))
	_, _ = os.Stat(filepath.Join(root, "tools", "go.mod"))
	_ = os.WriteFile(root+"/out.txt", nil, 0o644)
	_, _ = os.Open(filepath.Join(root, "data", "file.txt"))
}

func goodTrustedInternal(root, dir, rel, name string) {
	_, _ = os.Open(filepath.Join(root, rel))
	_, _ = os.Stat(filepath.Join(dir, name))
	_, _ = os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
}

func goodAckOnSink(root, userInput string) {
	//tops:ack G-46 path is validated by upstream upload naming
	_, _ = os.Open(filepath.Join(root, userInput))
}

func goodAckOnJoin(root, userInput string) {
	p := filepath.Join(root, userInput) //tops:ack G-46 join path is validated by upstream naming
	_, _ = os.Open(p)
}

func goodTarBase(root string, hdr *tar.Header) {
	_, _ = os.Open(filepath.Join(root, filepath.Base(hdr.Name)))
}

func goodZipBase(root string, f *zip.File) {
	_, _ = os.Open(filepath.Join(root, filepath.Base(f.Name)))
}

package g42

import (
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func TestProfileAllowed(t *testing.T) {
	for v, want := range map[string]bool{
		"": false, "1.27": false, "go1.25": false, "go1.26": false, "go1.26.11": false,
		"go1.27": true, "go1.27.0": true, "go1.27.4": true, "go1.28": true,
	} {
		if got := profileAllowed(v); got != want {
			t.Errorf("profileAllowed(%q) = %t, want %t", v, got, want)
		}
	}
}

// Only a top-level func TestMain(m *testing.M) is TestMain.
func TestTestMainSignature(t *testing.T) {
	for name, c := range map[string]struct {
		src  string
		want string
	}{
		"plain":        {"func TestMain(m *testing.M) {}", "m"},
		"other name":   {"func TestMain(main *testing.M) {}", "main"},
		"a method":     {"type s struct{}\n\nfunc (s) TestMain(m *testing.M) {}", ""},
		"a test":       {"func TestMain(t *testing.T) {}", ""},
		"by value":     {"func TestMain(m testing.M) {}", ""},
		"local type":   {"func TestMain(m *M) {}", ""},
		"unnamed":      {"func TestMain(*testing.M) {}", ""},
		"two":          {"func TestMain(m *testing.M, n int) {}", ""},
		"no body":      {"func TestMain(m *testing.M)", ""},
		"another func": {"func TestOther(m *testing.M) {}", ""},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "x_test.go", "package p\n\n"+c.src+"\n", 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, got := testMain(f); got != c.want {
			t.Errorf("%s: parameter %q, want %q", name, got, c.want)
		}
	}
}

func TestDirChecksLeaks(t *testing.T) {
	const check = "package p\n\nimport (\n\t\"testing\"\n\n\t\"go.uber.org/goleak\"\n)\n\nfunc TestMain(m *testing.M) { goleak.VerifyTestMain(m) }\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"no files":             {nil, false},
		"a check":              {map[string]string{"m_test.go": check}, true},
		"not a test file":      {map[string]string{"m.go": check}, false},
		"an unparsable file":   {map[string]string{"a_test.go": "package p\n\nfunc {\n"}, false},
		"unparsable and check": {map[string]string{"a_test.go": "package p\n\nfunc {\n", "m_test.go": check}, true},
		"an ignored name":      {map[string]string{"_m_test.go": check}, false},
		"another build":        {map[string]string{"m_test.go": "//go:build ignore\n\n" + check}, false},
	} {
		dir := t.TempDir()
		for file, body := range c.files {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Mkdir(filepath.Join(dir, "sub_test.go"), 0o750); err != nil {
			t.Fatal(err)
		}
		got, err := dirChecksLeaks(dir, false)
		if err != nil || got != c.want {
			t.Errorf("%s: %t, %v; want %t", name, got, err, c.want)
		}
	}
	if _, err := dirChecksLeaks(filepath.Join(t.TempDir(), "missing"), false); err == nil {
		t.Error("want an error from a directory that cannot be read")
	}
}

// The run's build, not the host's, decides which test files the reader sees.
func TestBuildContextSelectsTestFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nfunc F() { go func() {}() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	leak := "//go:build linux\n\npackage p\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"go.uber.org/goleak\"\n)\n\nfunc TestMain(m *testing.M) { goleak.VerifyTestMain(m) }\n\nvar _ = os.Exit\n"
	if err := os.WriteFile(filepath.Join(dir, "leak_linux_test.go"), []byte(leak), 0o644); err != nil {
		t.Fatal(err)
	}
	darwin := build.Default
	darwin.GOOS = "darwin"
	SetBuildContext(darwin)
	defer SetBuildContext(build.Default)
	if ok, err := dirChecksLeaks(dir, false); err != nil || ok {
		t.Fatalf("darwin context: ok=%v err=%v, want the linux-only leak file ignored", ok, err)
	}
	linux := build.Default
	linux.GOOS = "linux"
	SetBuildContext(linux)
	if ok, err := dirChecksLeaks(dir, false); err != nil || !ok {
		t.Fatalf("linux context: ok=%v err=%v, want the linux-only leak file seen", ok, err)
	}
}

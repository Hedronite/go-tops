package config

import (
	"slices"
	"testing"
)

func TestSetLoadResetRoundTrip(t *testing.T) {
	t.Cleanup(Reset)
	Reset()
	if got := Load(); got.ModuleDir != "" || got.Race || len(got.FuzzCalls) != 0 {
		t.Fatalf("zero Load = %+v, want zero Config", got)
	}
	in := Config{ModuleDir: "/module", Race: true, FuzzCalls: []string{"./internal/spec:Parse*"}}
	Set(in)
	if got := Load(); got.ModuleDir != "/module" || !got.Race || !slices.Equal(got.FuzzCalls, in.FuzzCalls) {
		t.Fatalf("Load = %+v, want %+v", got, in)
	}
	Reset()
	if got := Load(); got.ModuleDir != "" || got.Race || len(got.FuzzCalls) != 0 {
		t.Fatalf("Load after Reset = %+v, want zero Config", got)
	}
}

func TestSetAndLoadCopyFuzzCalls(t *testing.T) {
	t.Cleanup(Reset)
	calls := []string{"./a:F*"}
	Set(Config{FuzzCalls: calls})
	calls[0] = "./mutated:B*"
	if got := Load(); !slices.Equal(got.FuzzCalls, []string{"./a:F*"}) {
		t.Fatalf("caller edit changed stored FuzzCalls: %v", got.FuzzCalls)
	}
	loaded := Load()
	loaded.FuzzCalls[0] = "./other:C*"
	if got := Load(); !slices.Equal(got.FuzzCalls, []string{"./a:F*"}) {
		t.Fatalf("Load result edit changed stored FuzzCalls: %v", got.FuzzCalls)
	}
}

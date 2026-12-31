package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func compressed(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCachedBinary(t *testing.T) {
	cache := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("LocalAppData", cache)
	case "darwin":
		t.Setenv("HOME", cache)
	default:
		t.Setenv("XDG_CACHE_HOME", cache)
	}
	data := compressed(t, []byte("test binary"))
	const count = 10
	paths := make([]string, count)
	errors := make([]error, count)
	var wg sync.WaitGroup
	for i := range paths {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			paths[i], errors[i] = cachedBinary(data)
		}(i)
	}
	wg.Wait()
	for i, err := range errors {
		if err != nil {
			t.Fatal(err)
		}
		if paths[i] != paths[0] {
			t.Fatalf("cache paths differ: %q and %q", paths[i], paths[0])
		}
	}
	got, err := os.ReadFile(paths[0])
	if err != nil || string(got) != "test binary" {
		t.Fatalf("cached contents = %q, error = %v", got, err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(paths[0])
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("unexpected cached mode: %v, error: %v", info, err)
		}
	}
	other, err := cachedBinary(compressed(t, []byte("another binary")))
	if err != nil || other == paths[0] {
		t.Fatalf("different binary cache path = %q, error = %v", other, err)
	}
	if _, err := cachedBinary([]byte("invalid gzip")); err == nil {
		t.Fatal("invalid gzip was accepted")
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(paths[0]), ".tailwindcss-*"))
	if err != nil || len(files) != 0 {
		t.Fatalf("temporary files remain: %v, error: %v", files, err)
	}
}

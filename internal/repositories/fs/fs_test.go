package fs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"goth/internal/models"
)

func TestListFolders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "file"), "a")
	writeFile(t, filepath.Join(root, "b", "file"), "b")
	writeFile(t, filepath.Join(root, "c", "file"), "c")
	writeFile(t, filepath.Join(root, "d", "file"), "d")
	writeFile(t, filepath.Join(root, "c", "tosave"), "")
	writeFile(t, filepath.Join(root, "d", "saved"), "")
	writeFile(t, filepath.Join(root, "loose"), "x")

	folders, err := New().ListFolders(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []models.Folder{
		{Name: "a"},
		{Name: "b"},
		{Name: "c", Status: models.FolderStatusToSave},
		{Name: "d", Status: models.FolderStatusSaved},
	}
	if !reflect.DeepEqual(folders, want) {
		t.Fatalf("unexpected folders:\n got %+v\nwant %+v", folders, want)
	}
}

func TestCopyFolderMergeOverwriteAndProgress(t *testing.T) {
	src := t.TempDir()
	dest := t.TempDir()
	writeFile(t, filepath.Join(src, "foo", "nested", "file"), "new content")
	writeFile(t, filepath.Join(dest, "foo", "nested", "file"), "old content")
	writeFile(t, filepath.Join(dest, "foo", "extra"), "keep")

	var copied, total int64
	n, err := New().CopyFolder(context.Background(), src, dest, "foo", 0, func(c, t int64) {
		copied, total = c, t
	})
	if err != nil {
		t.Fatal(err)
	}

	if n != int64(len("new content")) || copied != n || total != n {
		t.Fatalf("unexpected progress: n=%d copied=%d total=%d", n, copied, total)
	}
	if got := readFile(t, filepath.Join(dest, "foo", "nested", "file")); got != "new content" {
		t.Fatalf("file was not overwritten: %q", got)
	}
	if got := readFile(t, filepath.Join(dest, "foo", "extra")); got != "keep" {
		t.Fatalf("existing file was removed: %q", got)
	}
}

func TestCopyFolderCancel(t *testing.T) {
	src := t.TempDir()
	dest := t.TempDir()
	writeFile(t, filepath.Join(src, "foo", "big"), string(make([]byte, 1024*1024)))

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	_, err := New().CopyFolder(ctx, src, dest, "foo", time.Millisecond, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestCopyFolderRejectsTraversal(t *testing.T) {
	_, err := New().CopyFolder(context.Background(), t.TempDir(), t.TempDir(), "../escape", 0, nil)
	if err == nil {
		t.Fatal("expected invalid name error")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

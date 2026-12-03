package fs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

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
	n, err := New().CopyFolder(context.Background(), src, dest, "foo", func(c, t int64) {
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

func TestCopyFolderPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := New().CopyFolder(ctx, t.TempDir(), t.TempDir(), "foo", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestCopyFolderRejectsTraversal(t *testing.T) {
	_, err := New().CopyFolder(context.Background(), t.TempDir(), t.TempDir(), "../escape", nil)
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

func TestValidateName(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../escape", "a/b", `a\b`, "/abs"} {
		if err := ValidateName(name); err == nil {
			t.Errorf("expected rejection of %q", name)
		}
	}
	for _, name := range []string{"foo", "foo bar", "..dots"} {
		if err := ValidateName(name); err != nil {
			t.Errorf("expected acceptance of %q, got %v", name, err)
		}
	}
}

func TestCopyFolderRefusesDestSymlink(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("O_NOFOLLOW protection is linux-only")
	}
	src := t.TempDir()
	dest := t.TempDir()
	writeFile(t, filepath.Join(src, "foo", "file"), "content")

	outside := filepath.Join(dest, "outside")
	writeFile(t, outside, "original")
	if err := os.MkdirAll(filepath.Join(dest, "foo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dest, "foo", "file")); err != nil {
		t.Fatal(err)
	}

	if _, err := New().CopyFolder(context.Background(), src, dest, "foo", nil); err == nil {
		t.Fatal("expected symlinked destination file to be refused")
	}
	data, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("symlink was followed, target content: %q", data)
	}
}

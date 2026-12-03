package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"goth/internal/models"
)

type ProgressFunc func(copied, total int64)

type FS interface {
	ListFolders(root string) ([]models.Folder, error)
	FolderStatus(root, name string) (string, error)
	SetFolderStatus(root, name, status string) error
	CopyFolder(ctx context.Context, srcRoot, destRoot, name string, onProgress ProgressFunc) (int64, error)
}

type osFS struct{}

func New() FS {
	return &osFS{}
}

func (f *osFS) ListFolders(root string) ([]models.Folder, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	folders := make([]models.Folder, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, models.Folder{Name: entry.Name(), Status: folderStatus(root, entry.Name())})
		}
	}

	sort.Slice(folders, func(i, j int) bool {
		return folders[i].Name < folders[j].Name
	})

	return folders, nil
}

func folderStatus(root, name string) string {
	for _, status := range []string{models.FolderStatusToSave, models.FolderStatusSaved} {
		if info, err := os.Stat(filepath.Join(root, name, status)); err == nil && info.Mode().IsRegular() {
			return status
		}
	}
	return ""
}

func (f *osFS) FolderStatus(root, name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}
	return folderStatus(root, name), nil
}

func (f *osFS) SetFolderStatus(root, name, status string) error {
	if err := validateName(name); err != nil {
		return err
	}
	if status != models.FolderStatusToSave && status != models.FolderStatusSaved && status != "" {
		return errors.New("invalid folder status")
	}

	dir := filepath.Join(root, name)
	for _, marker := range []string{models.FolderStatusToSave, models.FolderStatusSaved} {
		if err := os.Remove(filepath.Join(dir, marker)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	if status == "" {
		return nil
	}
	file, err := os.Create(filepath.Join(dir, status))
	if err != nil {
		return err
	}
	return file.Close()
}

func (f *osFS) CopyFolder(ctx context.Context, srcRoot, destRoot, name string, onProgress ProgressFunc) (int64, error) {
	if err := validateName(name); err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	src := filepath.Join(srcRoot, name)
	dest := filepath.Join(destRoot, name)

	total, err := folderSize(src)
	if err != nil {
		return 0, err
	}

	copied := int64(0)
	err = filepath.WalkDir(src, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		target := filepath.Join(dest, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !entry.Type().IsRegular() {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			in.Close()
			return err
		}

		err = copyFile(ctx, in, out, func(n int) {
			copied += int64(n)
			if onProgress != nil {
				onProgress(copied, total)
			}
		})

		inErr := in.Close()
		outErr := out.Close()
		if err != nil {
			return err
		}
		if outErr != nil {
			return outErr
		}
		if inErr != nil {
			return inErr
		}

		return os.Chmod(target, info.Mode().Perm())
	})

	return copied, err
}

func validateName(name string) error {
	if name == "" || name == "." || name == ".." || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) {
		return errors.New("invalid folder name")
	}
	return nil
}

func folderSize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	return total, err
}

func copyFile(ctx context.Context, in, out *os.File, onChunk func(int)) error {
	dst := &countingWriter{w: out, onWrite: func(n int) error {
		if onChunk != nil {
			onChunk(n)
		}
		return ctx.Err()
	}}
	_, err := io.CopyBuffer(dst, in, make([]byte, 64*1024))
	return err
}

type countingWriter struct {
	w       io.Writer
	onWrite func(int) error
}

func (w *countingWriter) Write(p []byte) (int, error) {
	n, err := w.w.Write(p)
	if n > 0 && w.onWrite != nil {
		if cbErr := w.onWrite(n); cbErr != nil {
			return n, cbErr
		}
	}
	return n, err
}

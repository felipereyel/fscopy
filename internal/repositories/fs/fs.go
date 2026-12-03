package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"goth/internal/models"
)

type ProgressFunc func(copied, total int64)

type FS interface {
	ListFolders(root string) ([]models.Folder, error)
	CopyFolder(ctx context.Context, srcRoot, destRoot, name string, throttle time.Duration, onProgress ProgressFunc) (int64, error)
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

func (f *osFS) CopyFolder(ctx context.Context, srcRoot, destRoot, name string, throttle time.Duration, onProgress ProgressFunc) (int64, error) {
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

		err = copyFile(ctx, in, out, throttle, func(n int) {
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

func copyFile(ctx context.Context, in, out *os.File, throttle time.Duration, onChunk func(int)) error {
	var src io.Reader = in
	if throttle > 0 {
		src = &throttledReader{ctx: ctx, r: in, delay: throttle}
	}

	dst := &countingWriter{w: out, onWrite: onChunk}
	_, err := io.CopyBuffer(dst, src, make([]byte, 64*1024))
	return err
}

type throttledReader struct {
	ctx   context.Context
	r     io.Reader
	delay time.Duration
}

func (r *throttledReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if err := sleepCtx(r.ctx, r.delay); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type countingWriter struct {
	w       io.Writer
	onWrite func(int)
}

func (w *countingWriter) Write(p []byte) (int, error) {
	n, err := w.w.Write(p)
	if n > 0 && w.onWrite != nil {
		w.onWrite(n)
	}
	return n, err
}

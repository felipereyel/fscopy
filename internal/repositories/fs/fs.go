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
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			in.Close()
			return err
		}

		base := copied
		err = copyContents(ctx, in, out, func(n int64) {
			copied = base + n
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

var errKernelCopyUnsupported = errors.New("kernel copy not supported")

const copyChunkSize = 8 << 20

func copyContents(ctx context.Context, in, out *os.File, onChunk func(int64)) error {
	copied := int64(0)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := copyRange(in, out, copyChunkSize)
		if n > 0 {
			copied += n
			if onChunk != nil {
				onChunk(copied)
			}
		}
		if errors.Is(err, errKernelCopyUnsupported) {
			return userSpaceCopy(ctx, in, out, copied, onChunk)
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
	}
}

func userSpaceCopy(ctx context.Context, in, out *os.File, copied int64, onChunk func(int64)) error {
	buf := make([]byte, 64*1024)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, readErr := in.Read(buf)
		if n > 0 {
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			copied += int64(n)
			if onChunk != nil {
				onChunk(copied)
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

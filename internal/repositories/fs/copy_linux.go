//go:build linux

package fs

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func copyRange(in, out *os.File, max int64) (int64, error) {
	n, err := unix.CopyFileRange(int(in.Fd()), nil, int(out.Fd()), nil, int(max), 0)
	if err != nil {
		switch err {
		case syscall.EINVAL, syscall.ENOSYS, syscall.EOPNOTSUPP, syscall.EPERM, syscall.EACCES, syscall.EXDEV:
			return int64(n), errKernelCopyUnsupported
		}
		return int64(n), err
	}
	return int64(n), nil
}

func openDest(path string, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|unix.O_NOFOLLOW, perm)
}

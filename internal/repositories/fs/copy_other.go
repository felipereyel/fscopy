//go:build !linux

package fs

import "os"

func copyRange(in, out *os.File, max int64) (int64, error) {
	return 0, errKernelCopyUnsupported
}

func openDest(path string, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
}

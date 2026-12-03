//go:build !linux

package fs

import "os"

func copyRange(in, out *os.File, max int64) (int64, error) {
	return 0, errKernelCopyUnsupported
}

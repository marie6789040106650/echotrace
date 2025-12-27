//go:build !windows
// +build !windows

package unlock

// ForceUnlockFile for non-Windows platforms (no-op)
func ForceUnlockFile(filePath string) error {
	return nil
}

// CloseSelfFileHandles for non-Windows platforms (no-op)
func CloseSelfFileHandles(filePath string) error {
	return nil
}

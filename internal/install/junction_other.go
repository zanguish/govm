//go:build !windows

package install

import "os"

func createJunction(junctionPath, targetPath string) error {
	return os.Symlink(targetPath, junctionPath)
}

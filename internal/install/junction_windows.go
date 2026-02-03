//go:build windows

package install

import (
	"os"
	"os/exec"
	"path/filepath"
)

func createJunction(junctionPath, targetPath string) error {
	if _, err := os.Lstat(junctionPath); err == nil {
		if err := os.Remove(junctionPath); err != nil {
			return err
		}
	}

	targetAbs, _ := filepath.Abs(targetPath)
	junctionAbs, _ := filepath.Abs(junctionPath)

	cmd := exec.Command("cmd", "/C", "mklink", "/J", junctionAbs, targetAbs)
	_, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}
	return nil
}

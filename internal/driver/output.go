package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
)

func publishImage(path string) error {
	image, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Could not locate output file %s (compile failed).", path)
	}
	defer os.Remove(path)
	plugin := strings.TrimSuffix(path, filepath.Ext(path)) + ".amxx"
	if err := writePlugin(plugin, image); err != nil {
		return fmt.Errorf("Error trying to write file %s.", plugin)
	}
	return nil
}

func writePlugin(filename string, image []byte) error {
	dir, err := os.MkdirTemp(filepath.Dir(filename), ".amxxpc-*")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	temp := filepath.Join(dir, "plugin.amxx")
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer os.Remove(temp)

	err = amxx.WritePlugin(file, image)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if info, err := os.Stat(filename); err == nil && info.Mode().IsRegular() {
		if err := os.Chmod(temp, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Rename(temp, filename)
}

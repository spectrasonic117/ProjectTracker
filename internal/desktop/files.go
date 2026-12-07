package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"unicode/utf8"
)

func writeBackup(path, snapshot string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".projecttracker-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(snapshot)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	// Replace the selected file only after the entire backup has been written.
	return os.Rename(file.Name(), path)
}

func readBackup(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", errors.New("el archivo no está codificado en UTF-8")
	}
	return string(data), nil
}

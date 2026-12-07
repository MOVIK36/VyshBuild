package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Переименование в пределах каталога публикует только целый файл.
func Save(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func SaveJSON(dir, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return Save(dir, name, data)
}

func List[T any](dir string) ([]T, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	values := []T{}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		var v T
		if err := ReadJSON(dir, f.Name(), &v); err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}

func ReadJSON(dir, name string, dest any) error {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

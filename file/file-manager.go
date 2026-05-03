package file

import (
	"encoding/json"
	"fmt"
	"os"
)

type FileManager[T any] struct {
	FilePath string
}

func New[T any](filePath string) *FileManager[T] {
	return &FileManager[T]{
		FilePath: filePath,
	}
}

func (fm *FileManager[T]) ReadFile() (T, error) {
	var result T

	file, err := os.Open(fm.FilePath)

	if os.IsNotExist(err) {
		return result, nil
	}

	if err != nil {
		return result, fmt.Errorf("open %s: %w", fm.FilePath, err)
	}

	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&result)

	if err != nil {
		return result, fmt.Errorf("decode: %w", err)
	}

	return result, nil
}

func (fm *FileManager[T]) WriteFile(data T) error {
	file, err := os.Create(fm.FilePath)

	if err != nil {
		return fmt.Errorf("create %s: %w", fm.FilePath, err)
	}

	encoder := json.NewEncoder(file)
	err = encoder.Encode(data)

	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	defer file.Close()

	return nil
}

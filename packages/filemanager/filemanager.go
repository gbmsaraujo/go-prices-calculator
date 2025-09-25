package filemanager

import (
	"errors"
	"os"
	"price_calculator/packages/conversion"
	"time"
)

type FileManager struct {
	InputFilePath  string
	OutputFilePath string
}

func (fm *FileManager) ReadFile() ([]byte, error) {
	file, err := os.ReadFile(fm.InputFilePath)

	if err != nil {
		return nil, errors.New(conversion.ConvertSprintln(err))
	}

	return file, nil
}

func (fm *FileManager) WriteFile(data []byte) error {
	time.Sleep(3 * time.Second)
	err := os.WriteFile(fm.OutputFilePath, data, 0644)

	if err != nil {
		return errors.New("error to open file")
	}

	return nil
}

func NewFileManager(inputFilePath, outputFilePath string) *FileManager {
	return &FileManager{
		InputFilePath:  inputFilePath,
		OutputFilePath: outputFilePath,
	}
}

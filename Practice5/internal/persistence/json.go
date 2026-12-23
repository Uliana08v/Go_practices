package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return tasks.State{
				NextID: 1,
				Tasks:  []tasks.Task{},
			}, nil
		}

		return tasks.State{}, fmt.Errorf("чтение файла: %w", err)
	}

	var state tasks.State

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("ошибка чтения JSON: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return tasks.State{}, fmt.Errorf("лишние данные после JSON")
	}

	if err := tasks.ValidateState(state); err != nil {
		return tasks.State{}, err
	}

	return state, nil
}

func Save(path string, state tasks.State) error {
	if err := tasks.ValidateState(state); err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("кодирование JSON: %w", err)
	}

	dir := filepath.Dir(path)

	temp, err := os.CreateTemp(dir, "tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла: %w", err)
	}

	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("запись временного файла: %w", err)
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("закрытие временного файла: %w", err)
	}

	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("замена файла данных: %w", err)
	}

	return nil
}
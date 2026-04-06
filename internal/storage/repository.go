package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"test-todo/internal/todo"
)

type Repository struct {
	path string
}

func NewRepository(path string) Repository {
	return Repository{path: path}
}

func DefaultPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("사용자 설정 디렉터리를 찾을 수 없습니다: %w", err)
	}

	return filepath.Join(configDir, todo.AppDirName, todo.DataFileName), nil
}

func (r Repository) Path() string {
	return r.path
}

func (r Repository) Load() ([]todo.Task, error) {
	if err := r.ensureDir(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		empty := []todo.Task{}
		if saveErr := r.Save(empty); saveErr != nil {
			return nil, saveErr
		}
		return empty, nil
	}
	if err != nil {
		return nil, fmt.Errorf("이슈 파일을 읽을 수 없습니다: %w", err)
	}

	if len(data) == 0 {
		return []todo.Task{}, nil
	}

	var tasks []todo.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("이슈 파일 형식이 올바르지 않습니다: %w", err)
	}

	for i := range tasks {
		tasks[i] = todo.NormalizeTask(tasks[i])
	}

	return todo.SortTasks(tasks), nil
}

func (r Repository) Save(tasks []todo.Task) error {
	if err := r.ensureDir(); err != nil {
		return err
	}

	normalized := todo.SortTasks(tasks)
	for i := range normalized {
		normalized[i] = todo.NormalizeTask(normalized[i])
	}

	data, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return fmt.Errorf("이슈 데이터를 직렬화할 수 없습니다: %w", err)
	}

	if err := writeFileAtomically(r.path, append(data, '\n'), "이슈"); err != nil {
		return err
	}

	return nil
}

func (r Repository) ensureDir() error {
	return ensureDir(r.path, "이슈 저장 디렉터리")
}

func ensureDir(path string, description string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("%s를 만들 수 없습니다: %w", description, err)
	}

	return nil
}

func writeFileAtomically(path string, data []byte, label string) error {
	tempFile, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp.*")
	if err != nil {
		return fmt.Errorf("임시 파일을 만들 수 없습니다: %w", err)
	}

	tempName := tempFile.Name()
	cleanup := func() {
		_ = os.Remove(tempName)
	}

	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		cleanup()
		return fmt.Errorf("%s 데이터를 임시 파일에 쓸 수 없습니다: %w", label, err)
	}

	if err := tempFile.Sync(); err != nil {
		_ = tempFile.Close()
		cleanup()
		return fmt.Errorf("임시 파일 동기화에 실패했습니다: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		cleanup()
		return fmt.Errorf("임시 파일을 닫을 수 없습니다: %w", err)
	}

	if err := os.Rename(tempName, path); err != nil {
		cleanup()
		return fmt.Errorf("%s 파일 교체에 실패했습니다: %w", label, err)
	}

	return nil
}

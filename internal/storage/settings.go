package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"test-todo/internal/todo"
)

type Settings struct {
	ShowGuide bool `json:"showGuide"`
}

func DefaultSettings() Settings {
	return Settings{ShowGuide: true}
}

type SettingsRepository struct {
	path string
}

func NewSettingsRepository(path string) SettingsRepository {
	return SettingsRepository{path: path}
}

func DefaultSettingsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("사용자 설정 디렉터리를 찾을 수 없습니다: %w", err)
	}

	return filepath.Join(configDir, todo.AppDirName, todo.SettingsFileName), nil
}

func (r SettingsRepository) Path() string {
	return r.path
}

func (r SettingsRepository) Load() (Settings, error) {
	if err := ensureDir(r.path, "설정 저장 디렉터리"); err != nil {
		return DefaultSettings(), err
	}

	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultSettings(), nil
	}
	if err != nil {
		return DefaultSettings(), fmt.Errorf("설정 파일을 읽을 수 없습니다: %w", err)
	}

	if len(data) == 0 {
		return DefaultSettings(), nil
	}

	settings := DefaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return DefaultSettings(), fmt.Errorf("설정 파일 형식이 올바르지 않습니다: %w", err)
	}

	return settings, nil
}

func (r SettingsRepository) Save(settings Settings) error {
	if err := ensureDir(r.path, "설정 저장 디렉터리"); err != nil {
		return err
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("설정 데이터를 직렬화할 수 없습니다: %w", err)
	}

	if err := writeFileAtomically(r.path, append(data, '\n'), "설정"); err != nil {
		return err
	}

	return nil
}

func (r SettingsRepository) SaveShowGuide(showGuide bool) error {
	return r.Save(Settings{ShowGuide: showGuide})
}

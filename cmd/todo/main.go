package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"test-todo/internal/storage"
	"test-todo/internal/tui"
)

func main() {
	path, err := storage.DefaultPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "저장 경로를 확인할 수 없습니다: %v\n", err)
		os.Exit(1)
	}

	repo := storage.NewRepository(path)
	tasks, taskLoadErr := repo.Load()

	settings := storage.DefaultSettings()
	settingsPath, settingsPathErr := storage.DefaultSettingsPath()
	var settingsRepo *storage.SettingsRepository
	var settingsLoadErr error
	if settingsPathErr == nil {
		repo := storage.NewSettingsRepository(settingsPath)
		settingsRepo = &repo
		settings, settingsLoadErr = repo.Load()
	}

	program := tea.NewProgram(
		tui.NewModelWithSettings(repo, settingsRepo, tasks, settings.ShowGuide, combineLoadErrors(taskLoadErr, settingsPathErr, settingsLoadErr)),
		tea.WithAltScreen(),
	)

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "애플리케이션 실행에 실패했습니다: %v\n", err)
		os.Exit(1)
	}
}

func combineLoadErrors(errs ...error) error {
	var messages []string
	for _, err := range errs {
		if err == nil {
			continue
		}
		messages = append(messages, err.Error())
	}
	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, " | "))
}

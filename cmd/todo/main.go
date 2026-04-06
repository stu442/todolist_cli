package main

import (
	"fmt"
	"os"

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
	tasks, loadErr := repo.Load()

	program := tea.NewProgram(
		tui.NewModel(repo, tasks, loadErr),
		tea.WithAltScreen(),
	)

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "애플리케이션 실행에 실패했습니다: %v\n", err)
		os.Exit(1)
	}
}

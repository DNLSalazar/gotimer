package timer

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type TimerModel struct {
	InitTime time.Time
	EndTime  time.Time
	Message  string
}

func InitialTimer(initTime, endTime time.Time, message string) TimerModel {
	return TimerModel{
		InitTime: initTime,
		EndTime:  endTime,
		Message:  message,
	}
}

func (m TimerModel) Init() tea.Cmd {
	tea.Tick(time.Second, func(time.Time) tea.Msg {
		return nil
	})
	return nil
}

func (m TimerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
		}
	}
	return m, nil
}

func (m TimerModel) View() string {
	return "1\n"
}

func CreateTimer(data TimerModel) *tea.Program {
	return tea.NewProgram(data)
}

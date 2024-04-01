package timer

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type TimerModel struct {
	InitTime             time.Time
	EndTime              time.Time
	Message              string
	totalDurationSeconds float64
}

func InitialTimer(duration time.Duration, message string) TimerModel {
	initTime := time.Now()
	endTime := initTime.Add(duration)
	return TimerModel{
		InitTime: initTime,
		EndTime:  endTime,
		Message:  message,
		totalDurationSeconds: duration.Seconds(),
	}
}

func (m TimerModel) Init() tea.Cmd {
	return tick()
}

func (m TimerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tickMsg:
		if time.Now().After(m.EndTime) {
			return m, tea.Quit
		}
		return m, tick()
	}
	return m, nil
}

func (m TimerModel) View() string {
	durationSince := time.Since(m.InitTime)
	durationUntil := time.Until(m.EndTime)
	percent := durationSince.Seconds() * 100 / durationUntil.Seconds()
	return fmt.Sprintf("TICKER --- Time Since %v --- Time until %v -- Percent %v\n -- init %v -- end %v", durationSince, durationUntil, percent, durationSince.Seconds(), durationUntil.Seconds())
}

func CreateTimer(data TimerModel) *tea.Program {
	return tea.NewProgram(data)
}

type (
	tickMsg  struct{}
	frameMsg struct{}
)

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func frame() tea.Cmd {
	return tea.Tick(time.Second/60, func(time.Time) tea.Msg {
		return frameMsg{}
	})
}

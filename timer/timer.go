package timer

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	padding  = 2
	maxWidth = 80
)

type TimerModel struct {
	InitTime             time.Time
	EndTime              time.Time
	Message              string
	totalDurationSeconds float64
	done                 bool
	progress             progress.Model
	percent              float64
}

func InitialTimer(duration time.Duration, message string) TimerModel {
	initTime := time.Now()
	endTime := initTime.Add(duration)

	var progress progress.Model = progress.New(progress.WithScaledGradient("#FF7CCB", "#FDFF8C"))
	return TimerModel{
		InitTime:             initTime,
		EndTime:              endTime,
		Message:              message,
		totalDurationSeconds: duration.Seconds(),
		progress:             progress,
	}
}

func (m TimerModel) Init() tea.Cmd {
	return tick()
}

func (m TimerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - padding*2 - 4
		if m.progress.Width > maxWidth {
			m.progress.Width = maxWidth
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tickMsg:
		if time.Now().After(m.EndTime) {
			m.done = true
			return m, tea.Quit
		}
		return m, tick()
	}
	return m, nil
}

func (m TimerModel) View() string {
	durationSince := time.Since(m.InitTime)
	durationUntil := time.Until(m.EndTime)
	m.percent = durationSince.Seconds() / m.totalDurationSeconds
	s := fmt.Sprintf("%v", m.Message)
	if m.done {
		s += fmt.Sprintf(" Done at %v", m.EndTime)
	}
	s += "\n" + m.progress.ViewAs(m.percent) + "    " + fmt.Sprintf("%v", durationUntil.Round(time.Second))
	return s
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

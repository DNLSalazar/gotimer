package timer

import (
	"fmt"
	"gotimer/audio"
	"math/rand/v2"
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

const (
	blue = iota + 1
	magenta
	yellow
	green
)

type Color struct {
	Name  string
	Value string
}

var Colors = map[int]Color{
	blue: {
		Value: "#0061FF",
		Name:  "blue",
	},
	magenta: {
		Value: "#FF06B7",
		Name:  "magenta",
	},
	yellow: {
		Value: "#FDFF8C",
		Name:  "yellow",
	},
	green: {
		Value: "#19E68C",
		Name:  "green",
	},
}

var Max = len(Colors)

func getRandomColor() int {
	return rand.IntN(Max) + 1
}

func ParseIntToColorIndex(n int) int {
	return n%Max + 1
}

func getColorsForNumbers(initColor, endColor int) (Color, Color) {
	var initColorIndex int = initColor
	var endColorIndex int = endColor

	if initColorIndex == 0 {
		initColorIndex = getRandomColor()
	} else {
		if initColorIndex > Max {
			initColorIndex = initColorIndex%Max + 1
		}
	}

	if endColorIndex == 0 {
		endColorIndex = getRandomColor()
	} else {
		if endColorIndex > Max {
			endColorIndex = endColorIndex%Max + 1
		}
	}

	return Colors[initColorIndex], Colors[endColorIndex]
}

func InitialTimer(duration time.Duration, message string, initColorIndex, endColorIndex int) TimerModel {
	initTime := time.Now()
	endTime := initTime.Add(duration)

	initColor, endColor := getColorsForNumbers(initColorIndex, endColorIndex)

	var progress progress.Model = progress.New(progress.WithScaledGradient(initColor.Value, endColor.Value))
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
	// TODO: Add press any key to exit functionality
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
			go audio.PlaySound()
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

package appargs

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"

	tea "github.com/charmbracelet/bubbletea"
)

type ArgsModel struct {
	inputs   []textinput.Model
	Duration time.Duration
	Message  string
	phase    int
}

const (
	duration = iota
	message
)

const (
	hotPink  = lipgloss.Color("#FF06B7")
	dartGray = lipgloss.Color("#767676")
)

var (
	inputStyle    = lipgloss.NewStyle().Foreground(hotPink)
	continueStyle = lipgloss.NewStyle().Foreground(dartGray)
)

func InitialModel() ArgsModel {
	var inputs []textinput.Model = make([]textinput.Model, 2)
	inputs[duration] = textinput.New()
	inputs[duration].Placeholder = "69m420s"
	inputs[duration].Focus()
	inputs[duration].CharLimit = 15
	inputs[duration].Width = 20
	inputs[duration].Prompt = ""
	inputs[duration].Validate = durationValidation

	inputs[message] = textinput.New()
	inputs[message].Placeholder = "Message"
	inputs[message].CharLimit = 30
	inputs[message].Width = 30

	return ArgsModel{
		inputs: inputs,
		phase:  0,
	}
}

func (m ArgsModel) Init() tea.Cmd {
	return nil
}

func (m ArgsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd = make([]tea.Cmd, len(m.inputs))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {

		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit

		case tea.KeyEnter:
			if m.phase == len(m.inputs)-1 {
				return m, tea.Quit
			}
			m.nextInput()

		case tea.KeyShiftTab, tea.KeyCtrlP:
			m.prevInput()

		case tea.KeyTab, tea.KeyCtrlN:
			m.nextInput()
		}
		for i := range m.inputs {
			m.inputs[i].Blur()
		}
		m.inputs[m.phase].Focus()
	}

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

func (m ArgsModel) View() string {
	return renderInputs(m)
}

func (m *ArgsModel) nextInput() {
	m.phase = (m.phase + 1) % len(m.inputs)
}

func (m *ArgsModel) prevInput() {
	m.phase--

	if m.phase < 0 {
		m.phase = len(m.inputs) - 1
	}
}

func renderInputs(m ArgsModel) string {
	var s string = ""
	s += "Please enter the duration in format <number>h<number>m<numbers> and a message for the timer:\n "
	s += fmt.Sprintf("The phase is %d\n", m.phase)

	s += inputStyle.Width(20).Render("Duration")
	s += m.inputs[duration].View()

	s += inputStyle.Width(30).Render("Message")
	s += m.inputs[message].View()
	return s
}

func durationValidation(durationString string) error {
	return nil
}

func CreateArgsApp(data ArgsModel) *tea.Program {
	return tea.NewProgram(data)
}

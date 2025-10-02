package appargs

import (
	"fmt"
	"strconv"
	"time"

	"github.com/DNLSalazar/gotimer/timer"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"

	tea "github.com/charmbracelet/bubbletea"
)

type ArgsModel struct {
	inputs       []textinput.Model
	Duration     *time.Duration
	Message      *string
	InitialColor *int
	EndColor     *int
	phase        int
	err          error
}

const (
	duration = iota
	message
	iColor
	eColor
)

const (
	hotPink  = lipgloss.Color("#FF06B7")
	dartGray = lipgloss.Color("#767676")
)

var (
	inputStyle    = lipgloss.NewStyle().Foreground(hotPink)
	continueStyle = lipgloss.NewStyle().Foreground(dartGray)
)

var colorsHelp = renderColorsHelp()

func InitialModel(time *time.Duration, msg *string, initColorIndex, endColorIndex *int) ArgsModel {
	var inputs []textinput.Model = make([]textinput.Model, 4)
	inputs[duration] = textinput.New()
	inputs[duration].Placeholder = "69m420s"
	inputs[duration].Focus()
	inputs[duration].CharLimit = 15
	inputs[duration].Width = 20
	inputs[duration].Prompt = ""

	inputs[message] = textinput.New()
	inputs[message].Placeholder = "Message"
	inputs[message].CharLimit = 30
	inputs[message].Width = 30

	inputs[iColor] = textinput.New()
	inputs[iColor].Placeholder = "1"
	inputs[iColor].CharLimit = 3
	inputs[iColor].Width = 20

	inputs[eColor] = textinput.New()
	inputs[eColor].Placeholder = "1"
	inputs[eColor].CharLimit = 3
	inputs[eColor].Width = 20

	return ArgsModel{
		inputs:       inputs,
		phase:        0,
		Duration:     time,
		Message:      msg,
		InitialColor: initColorIndex,
		EndColor:     endColorIndex,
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
				m.updateValue(eColor, m.inputs[eColor].Value())
				return m, tea.Quit
			}
			m.nextInput()

		case tea.KeyShiftTab, tea.KeyCtrlP:
			m.prevInput()

		case tea.KeyTab, tea.KeyCtrlN:
			m.nextInput()
		}
		for i := range m.inputs {
			m.updateValue(i, m.inputs[i].Value())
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

func (m ArgsModel) updateValue(i int, value string) {
	switch i {
	case duration:
		result, err := time.ParseDuration(value)
		if err != nil {
			m.err = err
			return
		}
		m.err = nil
		*m.Duration = result

	case message:
		*m.Message = value
	case iColor:
		value, err := strconv.Atoi(value)
		if err != nil {
			m.err = err
			return
		}
		*m.InitialColor = value

	case eColor:
		value, err := strconv.Atoi(value)
		if err != nil {
			m.err = err
			return
		}
		*m.EndColor = value

	default:
	}
}

func renderInputs(m ArgsModel) string {
	var s string = ""
	s += "Please enter the duration in format <number>h<number>m<numbers>s and a message for the timer:\n"

	if m.err != nil {
		s += fmt.Sprintf("Error on field %e\n", m.err)
	}

	s += inputStyle.Width(20).Render("Duration")
	s += m.inputs[duration].View()

	s += inputStyle.Width(30).Render("Message")
	s += m.inputs[message].View()
	s += "\n\n"
	s += inputStyle.Width(20).Render("Initial Color")
	s += m.inputs[iColor].View()
	s += inputStyle.Width(20).Render("End Color")
	s += m.inputs[eColor].View()
	s += colorsHelp
	return s
}

func renderColorsHelp() string {
	s := "\n\n"
	for i, v := range timer.Colors {
		s += lipgloss.NewStyle().Foreground(lipgloss.Color(v.Value)).Render(fmt.Sprintf("%s => ", v.Name))
		s += fmt.Sprint(i)
		if i%2 == 0 {
			s += "\n\n"
		} else {
			s += "			"
		}
	}
	return s
}

func CreateArgsApp(data ArgsModel) *tea.Program {
	return tea.NewProgram(data)
}

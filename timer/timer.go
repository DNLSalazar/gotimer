package timer

import tea "github.com/charmbracelet/bubbletea"

type TimerModel struct {
	Seconds int
	Message string
}

func initialTimer() TimerModel {
	return TimerModel{}
}

func (m TimerModel) Init() tea.Cmd {
	return nil
}

func (m TimerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m TimerModel) View() string {
	return ""
}

func CreateTimer() *tea.Program {
	return tea.NewProgram(initialTimer())
}

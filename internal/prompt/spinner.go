package prompt

import (
	"fmt"
	"os"
	"sync/atomic"

	spn "github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type SpinnerT struct {
	spinner   spn.Model
	prefix    string
	suffix    atomic.Value
	quitting  atomic.Bool
	cancelled bool
	done      chan bool
}

func newSpinner(prefix, suffix string) *SpinnerT {
	s := spn.New()
	s.Spinner = spn.Dot
	model := &SpinnerT{spinner: s, prefix: prefix}
	model.Text(suffix)
	return model
}

func (m *SpinnerT) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m *SpinnerT) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.quitting.Load() {
		return m, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.quitting.Store(true)
			m.cancelled = true
			return m, tea.Quit
		}
		return m, nil
	case error:
		return m, nil
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
}

func (m *SpinnerT) View() string {
	if m.quitting.Load() {
		return ""
	}
	return fmt.Sprintf("%s%s %s", m.prefix, m.spinner.View(), m.suffix.Load())
}

func (m *SpinnerT) Stop() {
	m.quitting.Store(true)
	if m.done != nil {
		<-m.done
	}
}

func (m *SpinnerT) Text(t string) {
	m.suffix.Store(t)
}

func (m *SpinnerT) Start() {
	if !isInteractive {
		fmt.Println(m.View())
		return
	}

	ch := make(chan bool)
	m.done = ch
	m.quitting.Store(false)
	m.cancelled = false
	go func() {
		defer close(ch)
		tea.NewProgram(m).Run()
		if m.cancelled {
			os.Exit(130)
		}
	}()
}

func StoppedSpinner(text string) *SpinnerT {
	spinner := newSpinner("", text)
	return spinner
}

func Spinner(text string) *SpinnerT {
	spinner := StoppedSpinner(text)
	spinner.Start()
	return spinner
}

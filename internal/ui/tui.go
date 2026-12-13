package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/game"
)

const tickInterval = 50 * time.Millisecond

type tickMsg time.Time

// Model は Bubble Tea の Model インタフェースを実装する。
type Model struct {
	g      game.GameState
	width  int
	height int
}

func New() Model {
	return Model{g: game.NewGameState()}
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up":
			m.g = m.g.IncrementVelocity()
		case "f":
			m.g = m.g.IncrementMultiplier()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tickMsg:
		m.g = m.g.Tick(tickInterval.Seconds())
		return m, tick()
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.width == 0 || m.height == 0 {
		return tea.NewView("")
	}
	v := tea.NewView(RenderFrame(m.g, m.width, m.height))
	v.AltScreen = true
	return v
}

// Start はプログラムを起動する。
func Start() error {
	p := tea.NewProgram(New())
	_, err := p.Run()
	return err
}

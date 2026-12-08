package ui

import (
	"fmt"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Juanrar/pomocli/internal/alarm"
)

// Countdown es el temporizador suelto: cuenta hacia atrás una duración, suena
// al llegar a cero y no guarda nada en el historial.
type Countdown struct {
	alarm         alarm.Player
	now           func() time.Time
	width, height int
	audioWarning  string

	total     time.Duration
	end       time.Time     // cuándo llega a cero si no está en pausa
	remaining time.Duration // lo que falta, congelado mientras está en pausa
	paused    bool
	showHelp  bool // ayuda de teclas visible mientras corre
	finished  bool
	tickID    int
	ringUntil time.Time
	ringID    int
}

// NewCountdown arma el temporizador y lo deja corriendo desde now().
func NewCountdown(d time.Duration, al alarm.Player, now func() time.Time, status string) Countdown {
	c := Countdown{alarm: al, now: now, width: defaultWidth, audioWarning: status, total: d}
	c.start()
	return c
}

func (c *Countdown) start() tea.Cmd {
	c.end = c.now().Add(c.total)
	c.remaining = c.total
	c.paused = false
	c.finished = false
	c.tickID++
	return c.tickCmd()
}

func (c Countdown) tickCmd() tea.Cmd {
	id := c.tickID
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return tickMsg{id: id} })
}

func (c Countdown) left() time.Duration {
	if c.paused || c.finished {
		return c.remaining
	}
	return max(c.end.Sub(c.now()), 0)
}

func (c Countdown) ringing() bool { return c.now().Before(c.ringUntil) }

func (c *Countdown) silence() {
	c.alarm.Stop()
	c.ringUntil = time.Time{}
}

func (c Countdown) Init() tea.Cmd { return c.tickCmd() }

func (c Countdown) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width, c.height = msg.Width, msg.Height
	case ringEndedMsg:
		if msg.id == c.ringID {
			c.ringUntil = time.Time{}
		}
	case tea.FocusMsg:
		if c.ringing() {
			c.silence()
		}
	case tickMsg:
		if msg.id != c.tickID || c.paused || c.finished {
			return c, nil
		}
		if c.left() > 0 {
			return c, c.tickCmd()
		}
		c.finished = true
		c.remaining = 0
		c.alarm.Start()
		c.ringUntil = c.now().Add(alarm.MaxRing)
		c.ringID++
		id := c.ringID
		return c, tea.Tick(alarm.MaxRing, func(time.Time) tea.Msg { return ringEndedMsg{id: id} })
	case tea.KeyPressMsg:
		if c.ringing() {
			c.silence()
			return c, nil
		}
		switch cmdKey(msg) {
		case "q", "esc", "ctrl+c":
			return c, tea.Quit
		case "space":
			if c.finished {
				return c, nil
			}
			if c.paused {
				c.end = c.now().Add(c.remaining)
				c.paused = false
				c.tickID++
				return c, c.tickCmd()
			}
			c.remaining = c.left()
			c.paused = true
		case "i":
			c.showHelp = !c.showHelp
		case "r":
			return c, c.start()
		case "enter":
			if c.finished {
				return c, c.start()
			}
		}
	}
	return c, nil
}

// clock da "MM:SS", o "H:MM:SS" desde una hora.
func clock(d time.Duration) string {
	secs := int(math.Ceil(d.Seconds()))
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

func (c Countdown) View() tea.View {
	w := c.width
	if w <= 0 {
		w = defaultWidth
	}
	text := clock(c.left())
	digits := text
	if big := BigDigits(text); w >= lipgloss.Width(big)+4 && c.height >= 13 {
		digits = colorBig(big, c.paused)
	} else if c.paused {
		digits = faintStyle.Render(text)
	}
	lines := []string{digits}
	if c.paused {
		lines = append(lines, lipgloss.NewStyle().Bold(true).Render("PAUSA"))
	}
	lines = append(lines, "")
	var help string
	if c.finished {
		lines = append(lines, breakPhase.Render("Tiempo terminado"))
		help = keyHelp([2]string{"enter", "otra vez"}, [2]string{"q", "salir"})
	} else {
		help = timerHelp(c.showHelp, [2]string{"espacio", "pausa"}, [2]string{"r", "reiniciar"}, [2]string{"q", "salir"})
	}
	lines = append(lines, "")
	if c.ringing() {
		lines = append(lines, ringingLine)
	}
	if c.audioWarning != "" {
		lines = append(lines, warnStyle.Render(truncate(c.audioWarning, max(w-4, 1))))
	}
	lines = append(lines, help)
	s := lipgloss.Place(w, c.height, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Center, lines...))
	v := tea.NewView(s)
	v.AltScreen = true
	v.ReportFocus = true
	return v
}

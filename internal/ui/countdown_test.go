package ui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func newTestCountdown(d time.Duration) (Countdown, *fakeAlarm, *time.Time) {
	now := time.Date(2026, 11, 19, 9, 0, 0, 0, time.Local)
	al := &fakeAlarm{}
	c := NewCountdown(d, al, func() time.Time { return now }, "")
	next, _ := c.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return next.(Countdown), al, &now
}

func cdSend(c Countdown, msg tea.Msg) (Countdown, tea.Cmd) {
	next, cmd := c.Update(msg)
	return next.(Countdown), cmd
}

func cdContent(c Countdown) string { return ansi.Strip(c.View().Content) }

func TestCountdownFinishesAndRings(t *testing.T) {
	c, al, now := newTestCountdown(5 * time.Minute)
	*now = now.Add(2 * time.Minute)
	c, cmd := cdSend(c, tickMsg{id: c.tickID})
	if cmd == nil || c.finished {
		t.Fatal("terminó antes de tiempo")
	}
	if got := clock(c.left()); got != "03:00" {
		t.Errorf("left = %s", got)
	}
	*now = now.Add(3 * time.Minute)
	c, _ = cdSend(c, tickMsg{id: c.tickID})
	if !c.finished || al.starts != 1 {
		t.Fatalf("finished = %v, starts = %d", c.finished, al.starts)
	}
	if !contains(cdContent(c), "Tiempo terminado") {
		t.Errorf("falta el aviso:\n%s", cdContent(c))
	}
	c, _ = cdSend(c, key("x"))
	if al.stops != 1 || c.ringing() {
		t.Error("la tecla no silenció la alarma")
	}
	c, _ = cdSend(c, key("enter"))
	if c.finished || clock(c.left()) != "05:00" {
		t.Errorf("enter no reinició: finished = %v, left = %s", c.finished, clock(c.left()))
	}
}

func TestCountdownPause(t *testing.T) {
	c, _, now := newTestCountdown(5 * time.Minute)
	*now = now.Add(time.Minute)
	c, _ = cdSend(c, spaceKey)
	*now = now.Add(10 * time.Minute)
	c, _ = cdSend(c, tickMsg{id: c.tickID})
	if c.finished || clock(c.left()) != "04:00" {
		t.Fatalf("en pausa: finished = %v, left = %s", c.finished, clock(c.left()))
	}
	c, _ = cdSend(c, spaceKey)
	*now = now.Add(time.Minute)
	if got := clock(c.left()); got != "03:00" {
		t.Errorf("después de reanudar left = %s", got)
	}
}

func TestCountdownQuit(t *testing.T) {
	c, _, _ := newTestCountdown(time.Minute)
	for _, k := range []string{"q", "esc"} {
		if _, cmd := cdSend(c, key(k)); cmd == nil {
			t.Errorf("%s no sale", k)
		}
	}
}

func TestClockShowsHours(t *testing.T) {
	if got := clock(90 * time.Minute); got != "1:30:00" {
		t.Errorf("clock = %s", got)
	}
}

func TestCountdownHelpToggleKeepsDigitsInPlace(t *testing.T) {
	for _, width := range []int{80, 81} {
		c, _, _ := newTestCountdown(5 * time.Minute)
		c, _ = cdSend(c, tea.WindowSizeMsg{Width: width, Height: 24})
		before := digitsCol(t, cdContent(c))
		c, _ = cdSend(c, tea.KeyPressMsg{Code: 'i', Text: "i"})
		if after := digitsCol(t, cdContent(c)); after != before {
			t.Errorf("ancho %d: los dígitos pasaron de la columna %d a la %d", width, before, after)
		}
	}
}

func TestCountdownHelpToggle(t *testing.T) {
	c, _, _ := newTestCountdown(5 * time.Minute)
	if v := cdContent(c); !contains(v, "i info") || contains(v, "reiniciar") {
		t.Fatalf("la ayuda debería arrancar oculta:\n%s", v)
	}
	c, _ = cdSend(c, key("i"))
	if v := cdContent(c); !contains(v, "reiniciar") {
		t.Fatalf("i no mostró la ayuda:\n%s", v)
	}
}

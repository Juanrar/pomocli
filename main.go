// Comando pomocli: pomodoro de terminal con lista de tareas.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Juanrar/pomocli/internal/alarm"
	"github.com/Juanrar/pomocli/internal/cycle"
	"github.com/Juanrar/pomocli/internal/store"
	"github.com/Juanrar/pomocli/internal/ui"
)

const errInvalidConfig = "-focus, -short y -long tienen que ser mayores que cero, y -every al menos 1"

func newFlagSet(cfg *cycle.Config) *flag.FlagSet {
	def := cycle.DefaultConfig()
	fs := flag.NewFlagSet("pomocli", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.DurationVar(&cfg.Focus, "focus", def.Focus, "duración del foco")
	fs.DurationVar(&cfg.Short, "short", def.Short, "duración del descanso corto")
	fs.DurationVar(&cfg.Long, "long", def.Long, "duración del descanso largo")
	fs.IntVar(&cfg.Every, "every", def.Every, "focos antes de cada descanso largo")
	return fs
}

const usage = "Uso: pomocli [flags]\n     pomocli <minutos>   temporizador suelto, por ejemplo: pomocli 15 o pomocli 90s"

// parseArgs lee los flags de duración o la duración del temporizador suelto.
// Si devuelve timer > 0, hay que correr el temporizador y cfg no importa.
// No imprime nada: devuelve los errores.
func parseArgs(args []string) (cfg cycle.Config, timer time.Duration, err error) {
	fs := newFlagSet(&cfg)
	if err := fs.Parse(args); err != nil {
		return cycle.Config{}, 0, err
	}
	switch {
	case fs.NArg() == 1 && fs.NFlag() == 0:
		timer, err = parseTimer(fs.Arg(0))
		return cycle.Config{}, timer, err
	case fs.NArg() > 0:
		return cycle.Config{}, 0, fmt.Errorf("argumento inesperado %q; el temporizador va solo (pomocli 15), sin flags ni más argumentos", fs.Arg(fs.NArg()-1))
	}
	if cfg.Focus <= 0 || cfg.Short <= 0 || cfg.Long <= 0 || cfg.Every < 1 {
		return cycle.Config{}, 0, errors.New(errInvalidConfig)
	}
	return cfg, 0, nil
}

// parseTimer acepta minutos enteros ("15") o una duración de Go ("90s", "1h30m").
func parseTimer(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if n, nerr := strconv.Atoi(s); nerr == nil {
		d, err = time.Duration(n)*time.Minute, nil
	}
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("duración inválida %q; usá minutos (15) o una duración como 90s o 1h30m, mayor que cero", s)
	}
	return d, nil
}

// explicitFlags devuelve los flags de duración que aparecen en args.
func explicitFlags(args []string) map[string]bool {
	var cfg cycle.Config
	fs := newFlagSet(&cfg)
	set := map[string]bool{}
	if fs.Parse(args) == nil {
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	}
	return set
}

// withFlagOverrides aplica sobre base solo los valores que el usuario pasó como flag.
func withFlagOverrides(base, flags cycle.Config, set map[string]bool) cycle.Config {
	if set["focus"] {
		base.Focus = flags.Focus
	}
	if set["short"] {
		base.Short = flags.Short
	}
	if set["long"] {
		base.Long = flags.Long
	}
	if set["every"] {
		base.Every = flags.Every
	}
	return base
}

func main() {
	cfg, timer, err := parseArgs(os.Args[1:])
	if err != nil {
		var dummy cycle.Config
		fs := newFlagSet(&dummy)
		fs.SetOutput(os.Stderr)
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, usage)
			fs.PrintDefaults()
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usage)
		fs.PrintDefaults()
		os.Exit(2)
	}

	if timer > 0 {
		runTimer(timer)
		return
	}

	path, err := store.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	st, err := store.Open(path)
	if err != nil {
		if errors.Is(err, store.ErrCorrupt) {
			fmt.Fprintf(os.Stderr, "No se pudo leer %s: %v. No toqué el archivo.\n", path, err)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
	cfg = withFlagOverrides(ui.LoadConfig(st), cfg, explicitFlags(os.Args[1:]))

	al, status := newAlarm()
	run(ui.New(st, cfg, al, time.Now, status))
}

// runTimer corre el temporizador suelto. No abre el archivo de datos.
func runTimer(d time.Duration) {
	al, status := newAlarm()
	run(ui.NewCountdown(d, al, time.Now, status))
}

func newAlarm() (alarm.Player, string) {
	al, err := alarm.New()
	if err != nil {
		return al, fmt.Sprintf("Sin audio (%v). Uso el bell de la terminal. Conectá los auriculares y reiniciá pomocli.", err)
	}
	return al, ""
}

func run(m tea.Model) {
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

package cli

import (
	"context"
	"fmt"

	app "kiber/App"
	"kiber/internal/term"
	"kiber/internal/wordmark"
)

const (
	reset     = "\x1b[0m"
	bold      = "\x1b[1m"
	dim       = "\x1b[38;2;110;118;128m"
	body      = "\x1b[38;2;200;208;218m"
	white     = "\x1b[38;2;238;243;248m"
	cyan      = "\x1b[38;2;62;181;212m"
	red       = "\x1b[38;2;200;55;75m"
	redBright = "\x1b[38;2;255;105;125m"
	green     = "\x1b[38;2;120;220;160m"
)

type screen int

const (
	screenMenu screen = iota
)

// menuEntry описывает один пункт меню. run == nil означает выход из приложения.
type menuEntry struct {
	title string
	run   func() error
}

var menu = []menuEntry{
	{title: "выставить кибероны", run: runKiberonsScript},
	{title: "Выход", run: nil},
}

// Run запускает полноэкранное TUI-меню и блокируется, пока пользователь не
// выберет "Выход" или не нажмёт Ctrl+C.
func Run() error {
	restoreOut, ok := term.Enable()
	if !ok {
		return fmt.Errorf("нужен терминал с поддержкой ANSI (Windows Terminal или PowerShell 7)")
	}
	restoreIn, err := term.StartInput()
	if err != nil {
		restoreOut()
		return fmt.Errorf("не удалось включить ввод с клавиатуры: %w", err)
	}

	defer func() {
		fmt.Print(reset + "\x1b[?25h\x1b[?1049l")
		restoreIn()
		restoreOut()
	}()

	fmt.Print("\x1b[?1049h\x1b[?25l")

	state := screenMenu
	selected := 0

	for {
		switch state {
		case screenMenu:
			drawMenu(selected)
		}

		key, err := term.ReadKey()
		if err != nil {
			return err
		}

		switch key {
		case term.KeyCtrlC:
			return nil

		case term.KeyUp:
			if state == screenMenu {
				selected = (selected + len(menu) - 1) % len(menu)
			}

		case term.KeyDown:
			if state == screenMenu {
				selected = (selected + 1) % len(menu)
			}

		case term.KeyEscape:
			// Подэкранов нет — остаёмся в меню.

		case term.KeyEnter:
			if state == screenMenu {
				item := menu[selected]
				if item.run == nil {
					return nil
				}
				if err := item.run(); err != nil {
					return err
				}
			}
		}
	}
}

func drawMenu(selected int) {
	fmt.Print("\x1b[2J\x1b[H")
	printBrand()
	fmt.Print("\n\n")

	for i, item := range menu {
		if item.run == nil {
			fmt.Println()
		}

		marker := "  "
		if i == selected {
			if item.run == nil {
				marker = redBright + "❯ " + reset
			} else {
				marker = cyan + "❯ " + reset
			}
		}

		switch {
		case item.run == nil && i == selected:
			fmt.Printf("  %s%s%sВыход%s\n", marker, bold, redBright, reset)
		case item.run == nil:
			fmt.Printf("  %s%sВыход%s\n", marker, red, reset)
		case i == selected:
			fmt.Printf("  %s%s%s%s%s\n", marker, bold, white, item.title, reset)
		default:
			fmt.Printf("  %s%s%s%s\n", marker, body, item.title, reset)
		}
	}

	fmt.Print("\n\n")
	fmt.Printf("  %s↑/↓ — выбор    Enter — открыть%s\n", dim, reset)
}

func printBrand() {
	fmt.Println()
	for _, line := range wordmark.Lines() {
		fmt.Print("  ")
		fmt.Println(line)
	}
	fmt.Printf("  %sK1BER ONE · CLI%s\n", dim, reset)
}

// runKiberonsScript запускает код основного скрипта (package app) и ждёт
// нажатия Enter перед возвратом в меню. Во время выполнения скрипта
// клавиатура продолжает читаться: Ctrl+C отменяет контекст скрипта,
// прерывая начисление киберонов, и возвращает в главное меню.
func runKiberonsScript() error {
	fmt.Printf("\n%sЗапускаю скрипт киберонов...%s\n\n", green, reset)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	keys := make(chan term.Key, 16)

	go func() {
		app.Run(ctx)
		close(done)
	}()

	go func() {
		for {
			k, err := term.ReadKey()
			if err != nil {
				return
			}
			keys <- k
		}
	}()

	for {
		select {
		case <-done:
			if ctx.Err() == context.Canceled {
				fmt.Printf("\n%sПрервано пользователем (Ctrl+C). Возврат в меню...%s\n", red, reset)
			} else {
				fmt.Printf("\n%sскрипт завершён.%s\n", green, reset)
			}
			fmt.Printf("\n%sНажмите Enter для возврата в меню...%s", dim, reset)
			for {
				k := <-keys
				if k == term.KeyEnter || k == term.KeyCtrlC {
					return nil
				}
			}

		case k := <-keys:
			if k == term.KeyCtrlC {
				cancel()
				// не возвращаемся сразу — ждём done, чтобы скрипт корректно завершился
			}
		}
	}
}

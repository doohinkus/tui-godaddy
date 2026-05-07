package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	tea "charm.land/bubbletea/v2"
	"tui-godaddy-cname/internal/config"
	"tui-godaddy-cname/internal/tui"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	if !config.IsValid(cfg) {
		fmt.Fprintf(os.Stderr, "Error: GODADDY_API_KEY and GODADDY_API_SECRET must be set\n")
		fmt.Fprintf(os.Stderr, "Copy .env.example to .env and fill in your credentials\n")
		os.Exit(1)
	}

	if len(os.Getenv("DEBUG")) > 0 {
		f, err := tea.LogToFile("debug.log", "debug")
		if err != nil {
			fmt.Printf("fatal: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
	}

	model := tui.NewModel(cfg)
	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

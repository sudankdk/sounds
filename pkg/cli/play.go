package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/briandowns/spinner"
	"github.com/common-nighthawk/go-figure"
	"github.com/fatih/color"
	"github.com/sudankdk/soundsoflife/pkg/audio"
	"github.com/sudankdk/soundsoflife/pkg/snippet"
)

func Play(name string, reg *snippet.Registery, player audio.Player) {
	snippet, ok := reg.Get(name)
	if !ok {
		color.Red("Error: Sound '%s' not found.", name)
		color.Yellow("Use 'sound list' to see available sounds.")
		os.Exit(1)
	}
	color.Cyan("Playing: %s", name)

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " Playing sound..."
	s.Start()

	if err := player.Play(snippet.Path); err != nil {
		s.Stop()
		color.Red("Error: Failed to play sound: %v", err)
		os.Exit(1)
	}

	s.Stop()
	color.Green("✓ Playback completed!")
}

func List(reg *snippet.Registery) {
	snippets := reg.List()
	if len(snippets) == 0 {
		color.Yellow("No sounds found.")
		return
	}
	color.Green("Available sounds:")
	fmt.Println("┌─────┬─────────────────────────┐")
	fmt.Println("│  #  │ Name                    │")
	fmt.Println("├─────┼─────────────────────────┤")
	for i, snippet := range snippets {
		fmt.Printf("│ %2d  │ %-23s │\n", i+1, snippet.Name)
	}
	fmt.Println("└─────┴─────────────────────────┘")
}

func Usage() {
	fig := figure.NewFigure("Sound Player", "slant", true)
	fig.Print()
	fmt.Println()

	color.Cyan("A simple CLI tool to play sound effects")
	fmt.Println()

	color.Green("Usage:")
	fmt.Printf("  sound list     - %s\n", color.YellowString("List all available sounds"))
	fmt.Printf("  sound play <name> - %s\n", color.YellowString("Play a sound by name"))
	fmt.Printf("  sound help      - %s\n", color.YellowString("Show this help message"))
	fmt.Println()

	color.Green("Examples:")
	color.White("  sound list")
	color.White("  sound play faaah")
	fmt.Println()

	color.Magenta("Enjoy your sounds! 🎵")
}

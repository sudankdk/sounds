package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/common-nighthawk/go-figure"
	"github.com/fatih/color"
	"github.com/sudankdk/soundsoflife/pkg/audio"
	"github.com/sudankdk/soundsoflife/pkg/cli"
	"github.com/sudankdk/soundsoflife/pkg/configs"
	"github.com/sudankdk/soundsoflife/pkg/snippet"
)

func main() {
	cfg, err := configs.LoadConfig()
	if err != nil {
		panic(err)
	}

	reg := snippet.NewRegistery()
	soundsDir := filepath.Join(cfg.Workspace, "sounds")
	if err := reg.Load(soundsDir); err != nil {
		panic(err)
	}

	player := audio.NewPlayer()

	// Display welcome banner
	fig := figure.NewFigure("Sound Player", "slant", true)
	fig.Print()
	color.Cyan("A simple CLI tool to play sound effects")
	fmt.Println()

	completer := func(d prompt.Document) []prompt.Suggest {
		s := []prompt.Suggest{
			{Text: "list", Description: "List all available sounds"},
			{Text: "play", Description: "Play a sound by name"},
			{Text: "help", Description: "Show help"},
			{Text: "exit", Description: "Exit the program"},
		}
		args := strings.Split(d.Text, " ")
		if len(args) <= 1 {
			return prompt.FilterHasPrefix(s, d.GetWordBeforeCursor(), true)
		}
		if args[0] == "play" && len(args) == 2 {
			sounds := reg.List()
			sugg := make([]prompt.Suggest, len(sounds))
			for i, sn := range sounds {
				sugg[i] = prompt.Suggest{Text: sn.Name, Description: "Play " + sn.Name}
			}
			return prompt.FilterHasPrefix(sugg, d.GetWordBeforeCursor(), true)
		}
		return []prompt.Suggest{}
	}

	executor := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		args := strings.Split(s, " ")
		cmd := args[0]
		switch cmd {
		case "list":
			cli.List(reg)
		case "play":
			if len(args) < 2 {
				color.Red("Usage: play <name>")
				return
			}
			cli.Play(args[1], reg, player)
		case "help":
			cli.Usage()
		case "exit":
			os.Exit(0)
		default:
			color.Red("Unknown command: %s", cmd)
			cli.Usage()
		}
	}

	p := prompt.New(
		executor,
		completer,
		prompt.OptionTitle("Sound Player CLI"),
		prompt.OptionPrefix("sound> "),
		prompt.OptionInputTextColor(prompt.Yellow),
		prompt.OptionSuggestionBGColor(prompt.DarkGray),
		prompt.OptionDescriptionBGColor(prompt.Blue),
		prompt.OptionSelectedSuggestionBGColor(prompt.Red),
		prompt.OptionSelectedDescriptionBGColor(prompt.DarkRed),
	)
	p.Run()
}

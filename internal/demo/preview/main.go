package main

import (
	"fmt"
	"image/color"
	"os"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/demo"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string) error {
	if len(args) != 4 {
		return fmt.Errorf("usage: preview SCENARIO WIDTH HEIGHT dark|light")
	}
	backgrounds := map[string]color.Color{"dark": color.Black, "light": color.White}
	background, ok := backgrounds[args[3]]
	if !ok {
		return fmt.Errorf("unknown background %q: use dark or light", args[3])
	}
	width, err := strconv.Atoi(args[1])
	if err != nil {
		return err
	}
	height, err := strconv.Atoi(args[2])
	if err != nil {
		return err
	}
	for _, scenario := range demo.Scenarios() {
		if scenario.Name == args[0] {
			model := demo.Send(scenario.Model(width, height), tea.BackgroundColorMsg{Color: background})
			fmt.Println(model.View().Content)
			return nil
		}
	}
	return fmt.Errorf("unknown scenario %q", args[0])
}

package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/kenyounot123/prq/internal/demo"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("usage: preview SCENARIO WIDTH HEIGHT")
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
			fmt.Println(scenario.Model(width, height).View().Content)
			return nil
		}
	}
	return fmt.Errorf("unknown scenario %q", args[0])
}

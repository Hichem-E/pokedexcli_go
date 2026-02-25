package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	var line string

	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			line = scanner.Text()
			clean_str := cleanInput(line)
			fmt.Printf("Your command was: %s\n", clean_str[0])
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

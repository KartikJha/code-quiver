package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadLine() ([]string, error) {
	scan := bufio.NewReader(os.Stdin)

	var inputs []string

	for {
		line, err := scan.ReadString('\n')
		if err != nil {
			break
		}
		inputs = append(inputs, strings.TrimSpace(line))
	}

	return inputs, nil
}

func main() {
	inputs, err := ReadLine()
	if err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}
	fmt.Println("Inputs:", inputs)
}

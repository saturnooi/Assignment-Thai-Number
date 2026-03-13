package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"thainum-assignment/thainum"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Input: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("read error: %v", err)
	}

	input = strings.TrimSpace(input)

	result, err := thainum.ReadThaiNumber(input)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	fmt.Println("Output: ", result)
}

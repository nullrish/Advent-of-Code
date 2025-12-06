package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input.txt")
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	dial := 50
	zero := 0
	for scanner.Scan() {
		line := scanner.Text()
		dir := line[0]
		number, _ := strconv.Atoi(strings.TrimSpace(line[1:]))
		if dir == 'L' {
			dial = (dial - number + 100) % 100
		} else {
			dial = (dial + number) % 100
		}

		if dial == 0 {
			zero += 1
		}
	}
	fmt.Println(zero)
}

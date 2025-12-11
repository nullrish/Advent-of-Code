package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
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
	password := 0
	for scanner.Scan() {
		line := scanner.Text()
		dir := line[0]
		number, _ := strconv.Atoi(strings.TrimSpace(line[1:]))
		zeroCount := 0
		if dir == 'L' {
			inverted := 0
			if dial > 0 {
				inverted = (100 - dial)
			}
			zeroCount = int(math.Abs(float64(inverted+number)) / 100)
			dial = mod(dial-number, 100)
		} else {
			zeroCount = int(math.Abs(float64(dial+number)) / 100)
			dial = mod(dial+number, 100)
		}
		password += zeroCount
	}
	fmt.Println(password)
}

func mod(a, b int) int {
	return (a%b + b) % b
}

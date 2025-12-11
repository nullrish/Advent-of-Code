package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("../input.txt")
	if err != nil {
		log.Fatalf("Failed to open file: %v", err.Error())
	}
	scanner := bufio.NewScanner(file)
	totalJolts := 0
	for scanner.Scan() {
		batteryBank := scanner.Text()
		totalJolts += largestJolts(batteryBank)
	}
	fmt.Println(totalJolts)
}

func largestJolts(batteryBank string) int {
	digits := []int{}
	for _, ch := range batteryBank {
		if ch >= '0' && ch <= '9' {
			digits = append(digits, int(ch-'0'))
		}
	}

	n := len(digits)
	need := 12
	remove := n - need

	stack := []int{}
	for _, d := range digits {
		for len(stack) > 0 && remove > 0 && stack[len(stack)-1] < d {
			stack = stack[:len(stack)-1]
			remove--
		}
		stack = append(stack, d)
	}

	if len(stack) > need {
		stack = stack[:need]
	}

	out := make([]byte, need)
	for i := range stack {
		out[i] = byte(stack[i] + '0')
	}
	val, _ := strconv.Atoi(string(out))
	return val
}

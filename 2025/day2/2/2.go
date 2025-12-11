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
	if !scanner.Scan() {
		log.Fatalf("Couldn't scan the file")
	}
	line := scanner.Text()
	ranges := strings.Split(line, ",")
	totalSum := 0
	for _, r := range ranges {
		bounds := strings.Split(r, "-")
		lower, _ := strconv.Atoi(bounds[0])
		upper, _ := strconv.Atoi(bounds[1])
		totalSum += calculateSumOfInvalid(lower, upper)
	}

	fmt.Println(totalSum)
}

func calculateSumOfInvalid(lower, upper int) int {
	sum := 0
	for i := lower; i <= upper; i++ {
		if hasRepeatition(strconv.Itoa(i)) {
			sum += i
		}
	}
	return sum
}

func hasRepeatition(num string) bool {
	n := len(num)
	found := false

	for i := 1; i <= n/2; i++ {
		if n%i != 0 {
			continue
		}

		sub := num[:i]
		repeated := strings.Repeat(sub, n/i)
		if repeated == num {
			found = true
			fmt.Println(num)
			break
		}
	}
	return found
}

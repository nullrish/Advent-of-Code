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
		if isSameNumber(strconv.Itoa(i)) {
			sum += i
		}
	}
	return sum
}

func isSameNumber(num string) bool {
	n := len(num)
	if n%2 != 0 {
		return false
	}
	starting := 0
	mid := (n / 2)

	for starting < n && mid < n {
		if num[starting] != num[mid] {
			return false
		}
		starting++
		mid++
	}
	println(num)
	return true
}

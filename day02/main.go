package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}

	fmt.Println("part1:", part1(lines))
	fmt.Println("part2:", part2(lines))
}

// roygbv
// 012345

// (t-c)%6
// ((t-c-1)%6)+1
// ((t-c+5)%6)+1

const colors = "roygbv"

func part1(lines []string) int {
	pr := strings.Join(lines, "")

	cur := 0
	total := 0
	for _, ch := range pr {
		target := strings.IndexRune(colors, ch)
		total += (target-cur+5)%6 + 1
		cur = target
	}
	return total
}

func part2(lines []string) int {
	pr := strings.Join(lines, "")
	var counts [6]int
	for _, ch := range pr {
		counts[strings.IndexRune(colors, ch)]++
	}

	cur := 0
	total := 0
	for range len(pr) {
		for k := range 6 {
			next := (cur - k + 6) % 6
			if counts[next] > 0 {
				counts[next]--
				total += 6 - k
				cur = next
				break
			}
		}
	}

	return total
}

package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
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

type entry struct {
	num string
	cnt int
}

func part1(lines []string) int {
	nums := map[string]int{}
	for _, line := range lines {
		nums[line]++
	}

	var entries []entry
	for num, cnt := range nums {
		entries = append(entries, entry{num, cnt})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(b.cnt, a.cnt)
	})

	top := entries[:3]

	res := 1
	for _, e := range top {
		n, _ := strconv.Atoi(e.num)
		res *= n
	}

	return res
}

func part2(lines []string) int {
	nums := map[string]int{}
	for _, line := range lines {
		nums[line]++
	}

	var entries []entry
	for num, cnt := range nums {
		entries = append(entries, entry{num, cnt})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.cnt, b.cnt)
	})

	top := entries[:3]

	res := 1
	for _, e := range top {
		n, _ := strconv.Atoi(e.num)
		res *= n
	}

	return res
}

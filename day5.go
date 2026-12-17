package main

import (
	"bufio"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func calculateStep(input string, currentValue int) int {
	switch input[0] {
	case '*':
		value, err := strconv.Atoi(input[1:])
		if err != nil {
			panic(err)
		}
		return currentValue * value
	case '/':
		value, err := strconv.Atoi(input[1:])
		if err != nil {
			panic(err)
		}
		return currentValue / value
	case 'o':
		value := strconv.FormatInt(int64(currentValue), 8)
		reValue, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		return reValue
	case 'b':
		return currentValue / 10
	default:
		value, err := strconv.Atoi(input)
		if err != nil {
			nums := strings.Split(input, "->")
			original, subs := nums[0], nums[1]
			// this is prbly easier to convert to a string and convert back to int
			strTop := fmt.Sprintf("%d", currentValue)
			strTop = strings.ReplaceAll(strTop, original, subs)
			newValue, err2 := strconv.Atoi(strTop)
			if err2 != nil {
				panic(err2)
			}
			return newValue
		}
		return (currentValue * 10) + value
	}
}

func permutationsWithRepeat[T any](items []T, maxLen, maxRepeat int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		n := len(items)
		if n == 0 || maxLen <= 0 || maxRepeat <= 0 {
			return
		}

		// Cap maxLen at total available slots across all items
		maxLen = min(maxLen, n*maxRepeat)

		counts := make([]int, n)
		curr := make([]T, 0, maxLen)

		var dfs func() bool
		dfs = func() bool {
			if len(curr) > 0 {
				if !yield(slices.Clone(curr)) {
					return false
				}
			}
			if len(curr) == maxLen {
				return true
			}

			for i := range n {
				if counts[i] >= maxRepeat {
					continue
				}
				counts[i]++
				curr = append(curr, items[i])

				if !dfs() {
					return false
				}

				curr = curr[:len(curr)-1]
				counts[i]--
			}
			return true
		}

		dfs()
	}
}

func day5_p1() {

	scanner := loadDayFile(5, false)

	scanner.Split(bufio.ScanWords)

	insSet := make([]string, 0)

	for scanner.Scan() {
		instruction := scanner.Text()
		instruction = strings.TrimSpace(instruction)
		instruction = instruction[1 : len(instruction)-1]
		insSet = append(insSet, instruction)
	}
	var p []string
	var mp = make(map[int]int)
	for p = range permutationsWithRepeat(insSet, 3, 3) {
		v := calculateStep(p[0], 0)
		for _, k := range p[1:] {
			v = calculateStep(k, v)
		}
		if _, ok := mp[v]; ok {
			mp[v] += 1
		} else {
			mp[v] = 1
		}
	}
	totalSum := 0
	for k := range mp {
		totalSum += k
	}
	fmt.Println(totalSum)
}

func day5_p2() {

	scanner := loadDayFile(5, false)

	scanner.Split(bufio.ScanWords)

	insSet := make([]string, 0)

	for scanner.Scan() {
		instruction := scanner.Text()
		instruction = strings.TrimSpace(instruction)
		instruction = instruction[1 : len(instruction)-1]
		insSet = append(insSet, instruction)
	}
	sort.Strings(insSet)
	var mp = make(map[int]int)
	var queue = make([]int, 0)
	queue = append(queue, 0)
	for len(queue) > 0 {
		first := queue[0]
		queue = queue[1:]
		for _, k := range insSet {
			v := calculateStep(k, first)
			_, ok := mp[v]
			if v <= 9999 && !ok {
				queue = append(queue, v)
				mp[v] = 0
			}
		}
	}
	totalSum := 0
	for k := range mp {
		totalSum += k
	}
	fmt.Println(totalSum)
}

package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
)

func day2_p1() {
	scanner := loadDayFile(2, true)
	scanner.Split(bufio.ScanBytes)
	pattern := [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	var steps = 0
	var ptr = 0
	for scanner.Scan() {
		b := scanner.Bytes()[0]
		for {
			ptr = (ptr + 1) % len(pattern)
			steps++
			if pattern[ptr] == b {
				break
			}
		}
	}
	fmt.Println(steps)
}

func day2_p2() {
	scanner := loadDayFile(2, false)
	scanner.Split(bufio.ScanBytes)
	//gbl_ptr := 0
	pattern := [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	freq_map := map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	idx_map := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	var steps = 0
	for scanner.Scan() {
		b := scanner.Bytes()[0]
		freq_map[b]++
	}
	fmt.Println(freq_map)

	// clean up empty patterns
	for _, k := range pattern {
		if freq_map[k] == 0 {
			delete(freq_map, k)
		}
	}
	//
	var av_map map[byte]int = maps.Clone(freq_map)
	if _, ok := freq_map['r']; ok {
		delete(av_map, 'r')
	}
	var jumpPattern [len(pattern) + 1]byte
	jumpPattern[0] = 'r'
	for i := 0; i < len(jumpPattern); i++ {
		var nxt byte = 0
		furthest := 0
		if len(av_map) == 0 {
			break
		}
		curr := jumpPattern[i]
		for tmp_nxt, _ := range av_map {
			var dist = 0
			if curr == tmp_nxt {
				dist = 6
			} else if idx_map[curr] < idx_map[tmp_nxt] {
				dist = int(math.Abs(float64(idx_map[curr] - idx_map[tmp_nxt])))
			} else {
				dist = (6 - idx_map[curr]) + idx_map[tmp_nxt]
			}
			if dist > furthest {
				furthest = dist
				nxt = tmp_nxt
			}
		}
		jumpPattern[i+1] = nxt
		delete(av_map, nxt)
	}
	ptr := 0
	for _, v := range jumpPattern {
		if _, ok := freq_map[v]; !ok {
			break
		}
		for range freq_map[v] {
			for {
				ptr = (ptr + 1) % len(pattern)
				steps++
				if pattern[ptr] == v {
					break
				}
			}
		}
	}
	fmt.Println(steps)
}

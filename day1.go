package main

import (
	"log"
	"math"
	"strconv"
)

func day1_p1() {
	scanner := loadDayFile(1, false)
	freqMap := make(map[int]int)

	for scanner.Scan() {
		val, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		if _, ok := freqMap[val]; ok {
			freqMap[val]++
		} else {
			freqMap[val] = 1
		}
	}
	rtn := 1
	for range 3 {
		freq := 0
		num := 0
		for k, v := range freqMap {
			if freq < v {
				freq = v
				num = k
			}
		}
		rtn *= num
		freqMap[num] = -1
	}
	log.Println(rtn)
}

func day1_p2() {
	scanner := loadDayFile(1, false)
	freqMap := make(map[int]int)

	for scanner.Scan() {
		val, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		if _, ok := freqMap[val]; ok {
			freqMap[val]++
		} else {
			freqMap[val] = 1
		}
	}
	rtn := 1
	for range 3 {
		freq := math.MaxInt32
		num := 0
		for k, v := range freqMap {
			if freq > v {
				freq = v
				num = k
			}
		}
		rtn *= num
		freqMap[num] = math.MaxInt32
	}
	log.Println(rtn)
}

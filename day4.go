package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

/*
my idea here is a
*/
func findShortestRepeatingString(s string) string {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[i] == s[j] {
				found := true
				for k := 0; (k + j) < len(s); k++ {
					if s[i+k] != s[j+k] {
						found = false
						break
					}
				}
				if found {
					return s[i:j]
				}
			}
		}
	}
	return s
}

func padRight(s, pad string, targetLen int) string {
	sLen := utf8.RuneCountInString(s)
	if sLen >= targetLen || pad == "" {
		return s
	}
	needed := targetLen - sLen
	padLen := utf8.RuneCountInString(pad)

	repeated := strings.Repeat(pad, (needed+padLen-1)/padLen)
	suffix := string([]rune(repeated)[:needed])
	return s + suffix
}

func checkIfStringsPaddedMatch(s1, s2 string, literal bool) bool {
	if len(s1) < len(s2) {
		s1 = padRight(s1, s1, len(s2))
	}
	for i := 0; i < len(s1); i++ {
		if (!literal && !(s1[i] == '?' || s2[i] == '?')) && s1[i] != s2[i] {
			return false
		}
	}
	//fmt.Printf("Matched %s %s %s\n", s1, s2, literal)
	return true
}

//func findShortestPatternHelper(s string, os *string) string {
//	//// current string - s
//	//// original string - os
//	//if len(s) == 0 {
//	//	return ""
//	//}
//	//i := 0
//	//for i = 0; i < len(s); i++ {
//	//	if s[i] == '?' {
//	//		break
//	//	}
//	//}
//	//if i == len(s) {
//	//	return s
//	//}
//	//trimmed := s[:i] + s[min(i+1, len(s)):]
//	////fmt.Println(trimmed)
//	//nextTrimmed := findShortestPatternHelper(trimmed, os)
//	//match := checkIfStringsPaddedMatch(trimmed, *os)
//	//match2 := checkIfStringsPaddedMatch(nextTrimmed, *os)
//	//if match && match2 {
//	//	if len(trimmed) < len(nextTrimmed) {
//	//		return trimmed
//	//	}
//	//	return nextTrimmed
//	//}
//	//if match {
//	//	return trimmed
//	//} else if match2 {
//	//	return nextTrimmed
//	//}
//	//return s
//	for i := 0; i < len(s); i++ {
//		if s[i] == '?' {
//			trim := s[i:] + s[min(i+1, len(s)):]
//		}
//	}
//}

func findShortestPatternHelper(s string, os *string, opt *[]string) string {
	if len(s) > 0 && checkIfStringsPaddedMatch(s, *os, false) {
		return s
	}
	if len(s) >= len(*os) {
		return ""
	}
	best := ""
	for _, o := range *opt {
		rtn := findShortestPatternHelper(s+o, os, opt)
		if rtn != "" && (best == "" || len(rtn) < len(best)) {
			best = rtn
		}
	}
	return best
}

func findShortestPattern(s string) string {
	opt := make([]string, 0)
	// create the smallest needed option
	//
	mp := make(map[string]int)
	for i := 0; i < len(s); i++ {
		if s[i] == '?' {
			continue
		}
		mp[string(s[i])]++
	}
	for k, _ := range mp {
		opt = append(opt, k)
	}
	//o??v???y
	//ooyvooyv
	if len(mp) == 0 {
		return "r"
	}
	return findShortestPatternHelper("", &s, &opt)
}

func shortestPeriod(s string) int {
	for p := 1; p < len(s); p++ {
		ok := true
		for i := p; i < len(s) && ok; i++ {
			// walk back in steps of p to the first non-'?' char in the same position class
			for j := i - p; j >= 0; j -= p {
				if s[j] != '?' {
					if s[i] != '?' && s[i] != s[j] {
						ok = false
					}
					break
				}
			}
		}
		if ok {
			return p
		}
	}
	return len(s)
}

func day4_p1() {
	scanner := loadDayFile(4, false)
	count := 0
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			//count++
			continue
		}
		if len(line) == 1 {
			count++
			continue
		}
		result := findShortestPattern(line)
		fmt.Printf("Input Data: %s\nOutput: %s (size: %d)\n", line, result, len(result))
		count += len(result)
	}
	fmt.Printf("Result: %d\n", count)
}

func day4_p2() {
	scanner := loadDayFile(4, false)
	largeText := ""
	for scanner.Scan() {
		largeText += strings.TrimSpace(scanner.Text())
	}
	result := shortestPeriod(largeText)
	fmt.Printf("Result: %d\n", result)
}

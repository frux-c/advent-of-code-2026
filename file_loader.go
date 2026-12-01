package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func loadDayFile(day int, test bool) *bufio.Scanner {
	prefix := ""
	if test {
		prefix = "s"
	} else {
		prefix = "l"
	}
	file, err := os.Open(filepath.Join("res", fmt.Sprintf("%s_day%d.txt", prefix, day)))
	if err != nil {
		panic(err)
	}
	return bufio.NewScanner(file)
}

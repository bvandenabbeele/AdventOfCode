package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func readFile(path string) ([][]bool, error) {
	var out [][]bool

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var b bool
	for scanner.Scan() {
		line := scanner.Text()
		row := make([]bool, len(line))
		for i, x := range strings.Split(line, "") {
			b = false
			if x == "#" {
				b = true
			}
			row[i] = b
		}
		out = append(out, row)
	}
	return out, nil
}

func part1(data [][]bool) (int, error) {
	var out int

	cols := len(data)
	rows := len(data[0])

	var end int

	for i := range rows {
		for j := range cols {
			if !data[i][j] {
				continue
			}
			end = min(rows-i, cols-j)
			for k := 1; k < end; k++ {
				if data[i][j+k] && data[i+k][j] && data[i+k][j+k] {
					out += 1
				}
			}
		}
	}
	return out, nil
}

func part2(data [][]bool) (int, error) {
	var out int

	cols := len(data)
	rows := len(data[0])

	var kEnd int
	var lEnd int

	for i := range rows {
		for j := range cols {
			if !data[i][j] {
				continue
			}
			kEnd = min(rows-i, cols-j)
			lEnd = min(j, rows-i)
			for k := 1; k < kEnd; k++ {
				for l := 0; l <= lEnd; l++ {
					if data[i+l][j+k] && data[i+k][j-l] && data[i+k-l][j+k+l] {
						out += 1
					}
				}
			}
		}
	}
	return out, nil
}

func main() {
	data, err := readFile("test_input.txt")
	if err != nil {
		log.Fatal(err)
	}

	p1, err := part1(data)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(p1)
	p2, err := part2(data)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(p2)
}

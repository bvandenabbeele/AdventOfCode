package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func readFile(path string) ([]int, error) {
	var out []int

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func main() {
	data, err := readFile("input.txt")
	if err != nil {
		return
	}
	counts := make(map[int]int)
	for _, n := range data {
		counts[n]++
	}
	var maxes [3]int
	maxes[0] = 0
	maxes[1] = 0
	maxes[2] = 0

	for k, v := range counts {
		if v >= counts[maxes[0]] {
			maxes[2] = maxes[1]
			maxes[1] = maxes[0]
			maxes[0] = k
		}
	}
	log.Println(maxes[0] * maxes[1] * maxes[2])
}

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

func countIds(data []int) map[int]int {
	counts := make(map[int]int)
	for _, n := range data {
		counts[n]++
	}
	return counts
}

func part1(data []int) int {
	counts := countIds(data)

	var maxes [3]int
	maxes[0] = 0
	maxes[1] = 0
	maxes[2] = 0

	for k, v := range counts {
		i := 0
		for i < len(maxes) {
			if v >= counts[maxes[i]] {
				j := len(maxes) - 1
				for j > i {
					maxes[j] = maxes[j-1]
					j -= 1
				}
				maxes[i] = k
				break
			}
			i += 1
		}

	}
	return maxes[0] * maxes[1] * maxes[2]
}

func part2(data []int) int {
	counts := countIds(data)

	var mins [3]int
	mins[0] = data[0]
	mins[1] = data[0]
	mins[2] = data[0]

	for k, v := range counts {
		i := 0
		for i < len(mins) {
			if v <= counts[mins[i]] {
				j := len(mins) - 1
				for j > i {
					mins[j] = mins[j-1]
					j -= 1
				}
				mins[i] = k
				break
			}
			i += 1
		}

	}
	return mins[0] * mins[1] * mins[2]
}

func main() {
	data, err := readFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	log.Println(part1(data))
	log.Println(part2(data))
}

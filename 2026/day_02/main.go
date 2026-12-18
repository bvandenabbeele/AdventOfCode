package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

var waypoints = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func readFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		return strings.Split(scanner.Text(), ""), nil
	}
	return nil, nil
}

func part1(data []string) (int, error) {
	var out int

	for i, _ := range data {
		var prev string
		if i == 0 {
			prev = "r"
		} else {
			prev = data[i-1]
		}
		d := waypoints[data[i]] - waypoints[prev]
		if d <= 0 {
			d += 6
		}
		out += d
	}

	return out, nil
}

func count(data []string) map[string]int {
	out := make(map[string]int)
	for _, x := range data {
		out[x]++
	}
	return out
}

func part2(data []string) (int, error) {
	var out int
	counts := count(data)
	wp := [6]string{"r", "v", "b", "g", "y", "o"}
	for i, _ := range wp {
		var prev string
		if i == 0 {
			prev = "r"
		} else {
			prev = wp[i-1]
		}
		d := waypoints[wp[i]] - waypoints[prev]
		if d <= 0 {
			d += 6
		}
		out += d + 6*(counts[wp[i]]-1)
	}
	return out, nil
}

func main() {
	data, err := readFile("input.txt")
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

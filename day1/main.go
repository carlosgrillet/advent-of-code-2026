package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic("cannot open the file")
	}

	elements := make(map[string]int)

	reader := bufio.NewReader(file)
	highest := 0

	for {
		number, _, err := reader.ReadLine()
		if err != nil {
			break
		}

		elements[string(number)] += 1
		highest = max(elements[string(number)], highest)
	}

	keys := make([]string, 0, len(elements))
	for key := range elements {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool { return elements[keys[i]] > elements[keys[j]] })

	total := 1
	top := 3
	for _, key := range keys {
		if top == 0 {
			break
		}
		keyNumber, err := strconv.Atoi(key)
		if err != nil {
			panic(fmt.Sprintf("cannot parse the number %s", key))
		}
		total *= keyNumber
		top--
	}

	fmt.Printf("%d\n", total)
}

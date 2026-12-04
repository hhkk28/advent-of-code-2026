// Problem link - https://adventofcode.com/2026/day/1

package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type kv struct {
	Key   int
	Value int
}

func main() {
	input, fileReadErr := os.ReadFile("./input.txt")
	if fileReadErr != nil {
		panic(fileReadErr)
	}
	inputString := string(input)
	inputNumArray := strings.Split(inputString, "\n")
	var inputNumMap = map[string]int{}
	var inputNumSlice []kv
	for _, num := range inputNumArray {
		num := strings.TrimSpace(num)
		if num != "" {
			inputNumMap[num]++
		}
	}

	for k, v := range inputNumMap {
		numKey, err := strconv.Atoi(k)
		if err == nil {
			inputNumSlice = append(inputNumSlice, kv{Key: numKey, Value: v})
		}
	}

	sort.Slice(inputNumSlice, func(i, j int) bool {
		if inputNumSlice[i].Value == inputNumSlice[j].Value {
			return inputNumSlice[i].Key < inputNumSlice[j].Key
		}
		return inputNumSlice[i].Value < inputNumSlice[j].Value
	})

	var res []kv
	if len(inputNumSlice) >= 3 {
		res = inputNumSlice[:3]
	} else {
		res = inputNumSlice[0:]
	}
	val := 1
	for _, kv := range res {
		val *= kv.Key
	}
	fmt.Println(res, val)
}

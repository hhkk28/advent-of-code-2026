// Problem link = https://adventofcode.com/2026/day/2

package main

import (
	"cmp"
	"fmt"
	"slices"
)

var weights = map[string]int{
	"r": 6,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func part1(inputString string) {
	res := 0

	for index, ch := range inputString {
		charString := string(ch)
		if index == 0 {
			res += weights[charString]
			continue
		}
		currentCharWeight := weights[charString]
		prevCharWeight := weights[string(inputString[index-1])]
		if currentCharWeight > prevCharWeight {
			res = res + currentCharWeight - prevCharWeight
		} else if currentCharWeight == prevCharWeight {
			res = res + 6
		} else if currentCharWeight < prevCharWeight {
			res = res + (6 - prevCharWeight + currentCharWeight)
		}
	}
	fmt.Println(res)
}

func part2(inputString string) {
	runes := []rune(inputString)
	slices.SortFunc(runes, func(a, b rune) int {
		charA := string(a)
		charB := string(b)
		return cmp.Compare(weights[charB], weights[charA])
	})
	part1(string(runes))
}

func main() {
	inputString := "bvobbvbvbrrvvoorrrvbvvbvvgvvogbgvgobrooorbvobbvvrvvrorgorbvovvgorvbbvbrbvovvrorbgvvvbvoboggovogrgvovbvgovrrbgbrborovvbgbobbovvrbgggbvorvvvvbbooovrbbvovvvgvboovbvovvvbrbovrvrbvvgogobvobbbvovovobovgrbrrvbovogvrbggbrvgrbobgvoovvbovbvvvvobbooorbbrovrbgvvrvrorgovgbvvoroorbvrgoggrrgobvvvbogbvvorovvrroooorgovgrvvovbvbvborrvobvbvbgvovrorbrggvbgvvogovovrbrvbovbvvbbbvvggvobvbvgrbbbgvbgbgvgvvbrbgvvrvorvooobboggrvgoovvvobgvvbvrvvbbbobovbobbovbovvovvrogoovvobborrbborbrobbbbggrorrrgvbvooogvvvvovvvvgbobrrvbbbgbbgbgbovbvvvobvovorbooobrbvbbovvbbbovbrvrgvbovrobgbroovrrogrrbgrbobovbvogoogvvvogorvvvgovovbrbvbrvvrrrogbovooogbgvvovvvvbogorgvovvvogoobobvvogbroobvovobobbvvbobrbovgogovrrbrgvrbggbvbbovooobovrvvvbgbvovvoobbgbvgbororvobbrobgovobvbbvvvvvogbvvvorbvrggovvovbbgvrvbrbbbboorooobbbgrvobvbvbrbgvvgbrrvbovoovvrrobrvggbborvbvbvoobgvvvborbvvrvorogbovoroorobrvvoogovobogvoogvbvbvvbbvgogvgrorgovbobbgoobbobbgrvgoorvbgvbrrvovovgvbvrrrgbovoobvvbbgobbrogoorrrbovggvvrvrbbbbrrvbvoovbvrvrrvogvrvbrrvovbobrvbvvrvvrggvbvogovvbrbvbobvvobrbogorgobbovoboorbrvogobrooobo"
	part1(inputString)
	part2(inputString)
}

package main

import (
	"sort"
	"strconv"
	"strings"
)

// Distributes ants across paths and calculates their movements
func SendAnts(n int, pathList []string) []string {
	pathLists := make([][]string, len(pathList))
	for i, path := range pathList {
		pathLists[i] = strings.Split(path, "-")
	}

	queue := make([][]string, len(pathList))
	for i := 1; i <= n; i++ {
		minStepsIndex := 0
		minSteps := len(pathLists[0]) + len(queue[0])
		for j, path := range pathLists {
			steps := len(path) + len(queue[j])
			if steps < minSteps {
				minSteps = steps
				minStepsIndex = j
			}
		}
		queue[minStepsIndex] = append(queue[minStepsIndex], strconv.Itoa(i))
	}

	container := make([][][]string, len(queue))
	for i, path := range queue {
		for _, ant := range path {
			adder := make([]string, len(pathLists[i]))
			for j, room := range pathLists[i] {
				adder[j] = "L" + ant + "-" + room
			}
			container[i] = append(container[i], adder)
		}
	}

	finalMoves := []string{}
	for _, paths := range container {
		for j, moves := range paths {
			for k, room := range moves {
				if j+k >= len(finalMoves) {
					finalMoves = append(finalMoves, room+" ")
				} else {
					finalMoves[j+k] += room + " "
				}
			}
		}
	}
	return ProcessStrings(finalMoves)
}

// Processes, sorts ants by IDs and formats the movements
func ProcessStrings(strs []string) []string {
	for i, s := range strs {
		words := strings.Fields(s)
		sort.Slice(words, func(i, j int) bool {
			num1, _ := strconv.Atoi(strings.Split(words[i], "-")[0][1:])
			num2, _ := strconv.Atoi(strings.Split(words[j], "-")[0][1:])
			return num1 < num2
		})
		strs[i] = strings.Join(words, " ")
	}
	return strs
}

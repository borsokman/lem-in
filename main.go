package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}
	originalFileLines, err := ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	// Validate the original file lines
	filteredLines := ValidateFile(originalFileLines)
	NoTwoDashes(filteredLines)
	NoThreeSpaces(filteredLines)

	// Use validated lines to populate the graph, call the DFS method, search for all possible paths, move ants using found paths
	GDFS := &Graph{Rooms: []*Room{}}
	if err := PopulateGraph(filteredLines, GDFS); err != nil {
		fmt.Print(err)
		return
	}
	allPathsDFS := []string{}
	var path string
	DFS(GDFS.StartRoomName, GDFS.EndRoomName, GDFS, path, &allPathsDFS)
	antNum := GDFS.Ants
	DFSSearch := SendAnts(antNum, allPathsDFS)

	// Print the content of original file
	fmt.Println(strings.Join(originalFileLines, "\n") + "\n")

	// Print the result
	for _, step := range DFSSearch {
		fmt.Println(step)
	}
	turn := len(DFSSearch)
	fmt.Printf("Total Turns: %v\n", turn)
}

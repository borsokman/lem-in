package main

import (
	"fmt"
	"strconv"
	"strings"
)

func PopulateGraph(lines []string, g *Graph) error {
	var err error

	// Parse the number of ants from the first line
	g.Ants, err = strconv.Atoi(lines[0])
	if err != nil {
		ExitWithError("First line must be a positive integer representing the number of ants")
	}
	if g.Ants <= 0 {
		ExitWithError("Number of ants must be greater than 0")
	}

	startRoomSet := false
	endRoomSet := false

	// Iterate over the remaining lines to populate the graph
	for i := 1; i < len(lines); i++ {
		line := lines[i]

		switch line {
		case "##start":
			if i+1 >= len(lines) || !IsValidRoom(lines[i+1]) {
				ExitWithError("##start must be followed by a valid room")
			}
			g.StartRoomName = strings.Fields(lines[i+1])[0]
			g.AddRoom(g.StartRoomName)
			startRoomSet = true
			i++ // Skip the next line since it's the start room
		case "##end":
			if i+1 >= len(lines) || !IsValidRoom(lines[i+1]) {
				ExitWithError("##end must be followed by a valid room")
			}
			g.EndRoomName = strings.Fields(lines[i+1])[0]
			g.AddRoom(g.EndRoomName)
			endRoomSet = true
			i++ // Skip the next line since it's the end room
		default:
			// Check if it's a room or a connection
			if IsValidRoom(line) {
				g.AddRoom(strings.Fields(line)[0])
			} else if strings.Contains(line, "-") {
				hyphen := strings.Split(line, "-")
				if len(hyphen) != 2 || hyphen[0] == hyphen[1] {
					ExitWithError("Invalid connection format")
				}
				g.AddLinks(hyphen[0], hyphen[1])
			} else {
				ExitWithError(fmt.Sprintf("Invalid line in input file: %s", line))
			}
		}
	}

	// Ensure that start and end rooms were set
	if !startRoomSet || !endRoomSet {
		ExitWithError("Missing ##start or ##end in input")
	}
	return nil
}

// Adds a new room, name, to a graph
func (g *Graph) AddRoom(name string) {
	g.Rooms = append(g.Rooms, &Room{Roomname: name, Connections: []string{}, Visited: false})
}

// Adds a link from one room to another
func (g *Graph) AddLinks(from, to string) {
	fromRoom := g.getRoom(from)
	toRoom := g.getRoom(to)
	if fromRoom == nil || toRoom == nil {
		ExitWithError(fmt.Sprintf("Room doesn't exist (%v-%v)", from, to))
	}
	if Contains(fromRoom.Connections, to) || Contains(toRoom.Connections, from) {
		ExitWithError(fmt.Sprintf("Duplicate Link (%v-%v)", from, to))
	}
	switch {
	case fromRoom.Roomname == g.EndRoomName:
		toRoom.Connections = append(toRoom.Connections, fromRoom.Roomname)
	case toRoom.Roomname == g.EndRoomName:
		fromRoom.Connections = append(fromRoom.Connections, toRoom.Roomname)
	case toRoom.Roomname == g.StartRoomName:
		toRoom.Connections = append(toRoom.Connections, fromRoom.Roomname)
	case fromRoom.Roomname == g.StartRoomName:
		fromRoom.Connections = append(fromRoom.Connections, toRoom.Roomname)
	default:
		fromRoom.Connections = append(fromRoom.Connections, toRoom.Roomname)
		toRoom.Connections = append(toRoom.Connections, fromRoom.Roomname)
	}
}

// Searches for a room by its name in the graph
func (g *Graph) getRoom(name string) *Room {
	for _, room := range g.Rooms {
		if room.Roomname == name {
			return room
		}
	}
	return nil
}

// Checks if a specific element exists in a slice
func Contains(slice []string, elem string) bool {
	for _, str := range slice {
		if str == elem {
			return true
		}
	}
	return false
}

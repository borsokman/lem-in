package main

// The Room structure keeps track of the roomname. The rooms that the the current room is connected to and if the room has been visited before
type Room struct {
	Roomname    string
	Connections []string
	Visited     bool
}

// The Graph structure keeps track of all rooms the ant can take, the start and end rooms of the path and the number of ants
type Graph struct {
	Rooms         []*Room
	StartRoomName string
	EndRoomName   string
	Ants          int
}

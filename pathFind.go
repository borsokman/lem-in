package main

// Performs a depth first search of a graph and returns the possible paths
func DFS(current, end string, g *Graph, path string, pathList *[]string) {
	curr := g.getRoom(current)
	if current != end {
		curr.Visited = true
	}
	if curr.Roomname == g.EndRoomName {
		path += current
	} else if !(curr.Roomname == g.StartRoomName) {
		path += current + "-"
	}

	if current == end {
		*pathList = append(*pathList, path)
		path = ""
		for i := 0; i < len(g.getRoom(g.StartRoomName).Connections); i++ {
			if g.getRoom(g.StartRoomName).Connections[i] == g.EndRoomName {
				g.getRoom(g.StartRoomName).Connections[i] = ""
			}
		}
		DFS(g.StartRoomName, end, g, path, pathList)
	}
	for i := 0; i < len(curr.Connections); i++ {
		if curr.Connections[i] == g.EndRoomName {
			curr.Connections[0], curr.Connections[i] = curr.Connections[i], curr.Connections[0]
		}
	}
	for _, roomName := range curr.Connections {
		if roomName == "" {
			continue
		}
		currRoom := g.getRoom(roomName)
		if !currRoom.Visited {
			DFS(currRoom.Roomname, end, g, path, pathList)
		}
	}
}

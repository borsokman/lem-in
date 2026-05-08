# lem-in

Welcome to the Lem-in Project!<br><br>
This application is a Go-based program that simulates a digital ant farm. <br> 
It reads a colony's structure and the number of ants from a file, computes the quickest path for the ants to reach their destination, and displays their movements.

## Table of Contents
- [Description](#description)
- [Features](#features)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Requirements](#requirements)
- [Learning Objectives](#learning-objectives)
- [Usage](#usage)
- [Last Updated](#last-updated) 
- [Authors](#authors) 

## Description

The Lem-in project is a command-line application designed to solve a pathfinding problem for ants in a simulated colony. The goal is to determine the quickest way to move all ants from a start room to an end room, considering constraints such as room capacity and tunnel usage. The program reads input from a file describing the colony's structure and outputs the solution, detailing the ants' movements through the tunnels.<br><br>

[Back To The Top](#lem-in)

## Features
- Simulates a digital ant farm with tunnels and rooms.
- Calculates the shortest path for ants to traverse the colony.
- Handles complex colonies with:
  - Circular paths.
  - Invalid input formats.
  - Rooms without connections.
- Provides detailed error messages for invalid data.
- Displays real-time ant movements with each turn.

[Back To The Top](#lem-in)

## Project Structure

```
lem-in
├── README.md
├── antMoving.go
├── go.mod
├── main.go
├── pathFind.go
├── populate.go
├── readAndValidate.go
├── struct.go
└── test
    ├── badexample00.txt
    ├── badexample01.txt
    ├── example00.txt
    ├── example01.txt
    ├── example02.txt
    ├── example03.txt
    ├── example04.txt
    ├── example05.txt
    ├── example06.txt
    └── example07.txt



```

[Back To The Top](#lem-in)

## Installation
- Install Go if you haven't already.
- Clone the repository to your local machine.
- Navigate to the project directory in your terminal.
- Run the program using:

```
go run main.go [test/example00.txt]
```
<br>

[Back To The Top](#lem-in)

## Requirements
- Golang 1.23.0 or higher. <br>
- A .txt input file<br>
    - See below for valid .txt file format <br>
    - [File Template for .txt](#usage)

<br>

[Back To The Top](#lem-in)

## Learning Objectives
- Algorithm Design:<br>
    - Understand pathfinding algorithms like DFS, BFS or Edmonds-Karp.<br>

- Data Structures:<br>
  - Manipulate graphs, queues, and maps effectively. <br>

- Error Handling in Go:<br>
    - Manage edge cases and provide informative error messages.<br>

- Input and Output Handling:<br>
    - Parse complex input formats and produce structured outputs.<br>

<br>

[Back To The Top](#lem-in)

## Usage
### Input Format
The input file should follow this format:

- Number of ants (integer).
- Room definitions: 
    - name coord_x coord_y.
- Start and end rooms prefixed with 
    - ##start
    - ##end
- Tunnel definitions: 
    - Room1-Room2.

#### Example:
```
3
##start
1 23 3
##end
0 9 5
1-0
```
#### Output Format
Each line represents a move:

- Lx-y indicates ant x moving to room y.

#### Example:
```
L1-1 L2-0
L1-0
Total Turns: 2
```

#### Your Terminal Output
```
$ go run main.go test/example00.txt

3
##start
1 23 3
##end
0 9 5
1-0

L1-1 L2-0
L1-0
Total Turns: 2
```

[Back To The Top](#lem-in)

## Last Updated
Last updated on 2025-01-28<br>

[Back To The Top](#lem-in)

## Authors
#### [Sagynbek Osmonaliev](https://01.gritlab.ax/git/sosmonal)
#### [Mayuree Reunsati](https://01.gritlab.ax/git/mreunsati)
#### [Geraldine Addamo](https://01.gritlab.ax/git/gaddamo)
#### [Joon Kim](https://01.gritlab.ax/git/jkim) <br>

[Back To The Top](#lem-in)
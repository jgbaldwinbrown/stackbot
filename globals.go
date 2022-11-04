package main

var (
	Forward = Move{0, "Forward"}
	Right = Move{1, "Right"}
	Backward = Move{2, "Backward"}
	Left = Move{3, "Left"}
)

const (
	North = 0
	East = 1
	South = 2
	West = 3
)

var dirVecs = []Vec{
	Vec{0, -1},
	Vec{1, 0},
	Vec{0, 1},
	Vec{-1, 0},
}

var basicDeck = []Card {Forward, Backward, Left, Right, Rotate(Left), Rotate(Right), ValueCard(0), ValueCard(1), ValueCard(2), ValueCard(3)}
var basicValueDeck = []Card{ValueCard(0), ValueCard(1), ValueCard(2), ValueCard(3)}
var basicInstructionDeck = []Card {Forward, Backward, Left, Right}

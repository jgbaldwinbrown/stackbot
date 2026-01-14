package main

import (
	"math/rand"
	"io"
	"os"
	"bufio"
	"fmt"
)

type Game struct {
	PlayerInput *bufio.Scanner
	Ship Ship
	Deck []Card
	ValueDeck []Card
	InstructionDeck []Card
	Hand1 []Card
	Hand2 []Card
	Turn int
	Over bool
}

func (g *Game) FprintStatus(w io.Writer) {
	g.Ship.FprintStatus(w)
	fmt.Println("")

	fmt.Println("P1 hand:")
	ShowHand(g.Hand1, os.Stdout)
	fmt.Println("")

	fmt.Println("P2 hand:")
	ShowHand(g.Hand2, os.Stdout)
	fmt.Println("")

	fmt.Println("Stack:")
	ShowHand(g.Ship.Stack, os.Stdout)
	fmt.Println("")

	fmt.Println("Instructions:")
	ShowHand(g.Ship.Instructions, os.Stdout)
	fmt.Println("")
}

func (g *Game) Running() bool {
	return !g.Over
}

func (g *Game) End() {
	fmt.Println(*g)
}

func HandlePlayer(hand *[]Card, deck []Card, ship *Ship, input *bufio.Scanner, out io.Writer) {
	cards := ChooseCards(hand, input)
	Play(ship, cards...)
	Step(ship)
	FillHand(hand, deck)
}

func (g *Game) RunTurn() {
	p := g.Turn % 2
	switch p {
	case 0:
		fmt.Fprintf(os.Stdout, "Player 1:\n");
		HandlePlayer(&g.Hand1, g.Deck, &g.Ship, g.PlayerInput, os.Stdout)
	case 1:
		fmt.Fprintf(os.Stdout, "Player 2:\n");
		HandlePlayer(&g.Hand2, g.Deck, &g.Ship, g.PlayerInput, os.Stdout)
	default:
		panic(fmt.Errorf("impossible player %v", p))
	}
	if g.Turn > 10 {
		g.Over = true
	}
	g.Turn++
}

func FillHand(hand *[]Card, deck []Card) {
	tofill := 5 - len(*hand)
	for i:=0; i<tofill; i++ {
		*hand = append(*hand, deck[rand.Intn(len(deck))])
	}
}

func NewGame() *Game {
	g := new(Game)
	g.Ship.Pos = Vec{5,5}
	g.Ship.Dir = North

	g.Deck = make([]Card, len(basicDeck))
	copy(g.Deck, basicDeck)

	g.InstructionDeck = make([]Card, len(basicInstructionDeck))
	copy(g.InstructionDeck, basicInstructionDeck)
	FillBlanks(&g.Ship.Instructions, 5)

	g.ValueDeck = make([]Card, len(basicValueDeck))
	copy(g.ValueDeck, basicValueDeck)

	FillHand(&g.Hand1, g.Deck)
	FillHand(&g.Hand2, g.Deck)

	g.PlayerInput = bufio.NewScanner(os.Stdin)

	return g
}

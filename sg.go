package main

import (
	"math/rand"
	"io"
	"os"
	"bufio"
	"strconv"
	"fmt"
)

type Instruction interface {
	Run(*Ship)
}

type Move struct {
	Val int
	Name string
}

type Rotate Move

func (m Move) Run(s *Ship) {
	if len(s.Stack) > 0 {
		v := Pop(&s.Stack)
		s.Pos = VecSum(s.Pos, VecScalarProd(dirVecs[(s.Dir + m.Val) % 4], v.(Value).Value()))
	}
}

func (m Move) Face() string {
	return "Move " + m.Name
}

func (r Rotate) Run(s *Ship) {
	if len(s.Stack) > 0 {
		v := Pop(&s.Stack).(Value).Value()
		for i:=0; i<int(v); i++ {
			s.Dir = (s.Dir + r.Val) % 4
		}
	}
}

func (r Rotate) Face() string {
	return "Turn " + r.Name
}

type Value interface {
	Value() int
}

type ValueCard int

func (v ValueCard) Value() int {
	return int(v)
}

func (v ValueCard) Face() string {
	return fmt.Sprintf("%v", v)
}

type Card interface {
	Face() string
}

func ShowHand(hand []Card, w io.Writer) {
	for _, card := range hand {
		fmt.Fprintln(w, card.Face())
	}
}

func Play(c Card, s *Ship) {
	if _, ok := c.(Instruction); ok {
		Push(&s.Instructions, c)
		return
	}
	if _, ok := c.(Value); ok {
		Push(&s.Stack, c)
		return
	}
	panic(fmt.Errorf("Cannot play card %v", c))
}

type Ship struct {
	Pos Vec
	Dir int
	Stack []Card
	Instructions []Card
}

func DirRepr(dir int) byte {
	switch dir {
	case 0: return byte('^')
	case 1: return byte('>')
	case 2: return byte('v')
	case 3: return byte('<')
	default: panic(fmt.Errorf("impossible dir %v", dir))
	}
	return 0
}

func (s *Ship) FprintStatus(w io.Writer) {
	view := []string {
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
		" . . . . . . . . . .",
	}
	bline := []byte(view[s.Pos.Y])
	bline[(s.Pos.X * 2) + 1] = DirRepr(s.Dir)
	view[s.Pos.Y] = string(bline)

	for _, line := range view {
		fmt.Println(line)
	}
}

func Step(s *Ship) {
	if len(s.Instructions) > 0 && len(s.Stack) > 0 {
		PopFront(&s.Instructions).(Instruction).Run(s)
	}
}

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

func ChooseCard(hand *[]Card, input *bufio.Scanner) Card {
	fmt.Printf("Choose a card using 0-based index: %v\n", hand)
	var err error = fmt.Errorf("need to choose a card")
	var idx int64
	for err != nil {
		ok := input.Scan()
		if !ok {
			panic(fmt.Errorf("Input reader somehow closed"))
		}
		idx, err = strconv.ParseInt(input.Text(), 0, 64)
	}
	return PopMid(hand, int(idx))
}

func HandlePlayer(hand *[]Card, deck []Card, ship *Ship, input *bufio.Scanner, out io.Writer) {
	card := ChooseCard(hand, input)
	Play(card, ship)
	Step(ship)
	FillHand(hand, deck)
}

func (g *Game) RunTurn() {
	p := g.Turn % 2
	switch p {
	case 0:
		HandlePlayer(&g.Hand1, g.Deck, &g.Ship, g.PlayerInput, os.Stdout)
	case 1:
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
	FillHand(&g.Ship.Instructions, g.InstructionDeck)

	g.ValueDeck = make([]Card, len(basicValueDeck))
	copy(g.ValueDeck, basicValueDeck)
	FillHand(&g.Ship.Stack, g.ValueDeck)

	FillHand(&g.Hand1, g.Deck)
	FillHand(&g.Hand2, g.Deck)

	g.PlayerInput = bufio.NewScanner(os.Stdin)

	return g
}

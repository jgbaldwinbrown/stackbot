package main

import (
	"os"
	"bufio"
	"strconv"
	"time"
	"fmt"
	"math/rand"
)

type Instruction interface {
	Run(*Ship)
}

type Move int

type Rotate int

const (
	Forward Move = 0
	Right Move = 1
	Backward Move = 2
	Left Move = 3
)

var (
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

func VecSum(vs ...Vec) Vec {
	sum := Vec{0,0}
	for _, v := range vs {
		sum.X += v.X
		sum.Y += v.Y
	}
	return sum
}

func VecScalarProd(v Vec, s int) Vec {
	return Vec {
		X: v.X * s,
		Y: v.Y * s,
	}
}

func (m Move) Run(s *Ship) {
	if len(s.Stack) > 0 {
		v := Pop(&s.Stack)
		s.Pos = VecSum(s.Pos, VecScalarProd(dirVecs[(s.Dir + int(m)) % 4], v.(Value).Value()))
	}
}

func (m Move) Card() {}

func (r Rotate) Run(s *Ship) {
	if len(s.Stack) > 0 {
		v := Pop(&s.Stack).(Value).Value()
		for i:=0; i<int(v); i++ {
			s.Dir = (s.Dir + int(r)) % 4
		}
	}
}

func (r Rotate) Card() {}

type Value interface {
	Value() int
}

type ValueCard int

func (v ValueCard) Value() int {
	return int(v)
}

func (v ValueCard) Card() {}

type Card interface {
	Card()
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

type Vec struct {
	X int
	Y int
}

func Pop[T any](s *[]T) T {
	i := len(*s) - 1
	t := (*s)[i]
	*s = (*s)[:i]
	return t
}

func Push[T any](s *[]T, t T) {
	*s = append(*s, t)
}

func PushFront[T any](s *[]T, t T) {
	news := make([]T, len(*s)+1)
	copy(news[1:], *s)
	news[0] = t
	*s = news
}

func PopFront[T any](s *[]T) T {
	t := (*s)[0]
	*s = (*s)[1:]
	return t
}

func PushMid[T any](s *[]T, i int, val T) {
	switch i {
	case 0:
		PushFront(s, val)
		return
	case 1:
		Push(s, val)
		return
	default:
	}
	*s = append((*s)[:i+1], (*s)[i:]...)
	(*s)[i] = val
}

func PopMid[T any](s *[]T, i int) T {
	switch i {
	case 0:
		return PopFront(s)
	case len(*s)-1:
		return Pop(s)
	default:
	}
	val := (*s)[i]
	*s = append((*s)[:i], (*s)[i+1:]...)
	return val
}

type Ship struct {
	Pos Vec
	Dir int
	Stack []Card
	Instructions []Card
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

func (g *Game) RunTurn() {
	p := g.Turn % 2
	switch p {
	case 0:
		card := ChooseCard(&g.Hand1, g.PlayerInput)
		Play(card, &g.Ship)
		fmt.Println("p1 played")
		fmt.Println(*g)

		Step(&g.Ship)
		fmt.Println("p1 stepped")
		fmt.Println(*g)

		FillHand(&g.Hand1, g.Deck)
		fmt.Println("p1 filled")
		fmt.Println(*g)

	case 1:
		Play(PopFront(&g.Hand2), &g.Ship)
		fmt.Println("p2 played")
		fmt.Println(*g)

		Step(&g.Ship)
		fmt.Println("p2 stepped")
		fmt.Println(*g)

		FillHand(&g.Hand2, g.Deck)
		fmt.Println("p2 filled")
		fmt.Println(*g)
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

func main() {
	rand.Seed(time.Now().UnixNano())
	game := NewGame()
	fmt.Println(game)
	for game.Running() {
		game.RunTurn()
		fmt.Println(game)
	}
	game.End()
}

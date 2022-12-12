package main

import (
	"io"
	"fmt"
)

type Card interface {
	Face() string
}

func ShowHand(hand []Card, w io.Writer) {
	for _, card := range hand {
		fmt.Fprintln(w, card.Face())
	}
}

func Play(s *Ship, cs ...Card) {
	for _, c := range cs {
		PlayOne(c, s)
	}
}

func PlayOne(c Card, s *Ship) {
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


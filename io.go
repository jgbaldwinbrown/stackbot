package main

import (
	"strings"
	"bufio"
	"strconv"
	"fmt"
)

func ParseCommand(line string) ([]int, error) {
	words := strings.Split(line, " ")
	idxs := make([]int, len(words))
	for i, word := range words {
		idx, err := strconv.ParseInt(word, 0, 64)
		if err != nil {
			return nil, err
		}
		idxs[i] = int(idx)
	}
	return idxs, nil
}

func CompatibleCards(chosen []Card) bool {
	ninst := 0
	nval := 0
	valneeded := 0
	for _, card := range chosen {
		if inst, ok := card.(Instruction); ok {
			ninst++
			valneeded = inst.ValsConsumed()
		}
		if _, ok := card.(Value); ok {
			nval++
		}
	}
	return ninst == 1 && nval == valneeded
}

func HandleCommand(hand *[]Card, command string) ([]int, []Card, error) {
	idxs, err := ParseCommand(command)
	if err != nil {
		return nil, nil, err
	}

	if HasDups(idxs) {
		return nil, nil, fmt.Errorf("Duplicate items chosen: %v", idxs)
	}

	chosen, err := GetMids(*hand, idxs)
	if err != nil {
		return nil, nil, err
	}

	if !CompatibleCards(chosen) {
		return nil, nil, fmt.Errorf("Chosen cards %v are incompatible", chosen)
	}

	return idxs, chosen, nil
}

func ChooseCards(hand *[]Card, input *bufio.Scanner) []Card {
	fmt.Printf("Choose cards using 0-based index: %v\n", hand)
	var err error = fmt.Errorf("need to choose a card")
	var idxs []int
	var chosen []Card

	for err != nil {
		ok := input.Scan()
		if !ok {
			panic(fmt.Errorf("Input reader somehow closed"))
		}

		idxs, chosen, err = HandleCommand(hand, input.Text())
		if err != nil {
			fmt.Println("Error:", err)
		}
	}

	_, err = PopMids(hand, idxs)
	if err != nil {
		panic(fmt.Errorf("ChooseCards: somehow trying to use PopMids with bad inputs: %v %v", hand, idxs))
	}

	return chosen
}


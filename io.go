package main

import (
	"bufio"
	"strconv"
	"fmt"
)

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


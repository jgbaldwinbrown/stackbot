package main

type Blank struct {}

func (m Blank) Run(s *Ship) {}

func (m Blank) ValsConsumed() int { return 0 }

func (m Blank) Face() string {
	return "Blank"
}

func FillBlanks(hand *[]Card, n int) {
	for i:=0; i<n; i++ {
		*hand = append(*hand, Blank{})
	}
}

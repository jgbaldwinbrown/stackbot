package main

import (
	"fmt"
	"io"
)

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


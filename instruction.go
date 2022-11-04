package main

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


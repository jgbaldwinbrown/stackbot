package main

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

type Vec struct {
	X int
	Y int
}


package main

import (
	"fmt"
)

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


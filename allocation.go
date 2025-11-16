package main

import (
	"os"
	"runtime"
	"runtime/trace"
)

var global Point

type Point struct {
	X int
	Y int
}

func ReturnCopy() Point {
	point := Point{X: 0, Y: 0}
	return point
}

//go:noinline
func ReturnPointer() *Point {
	point := Point{X: 1, Y: 1}
	return &point
}

func Print(p *Point) {
	global = *p
}

func PrintCopy(p Point) {
	println(p.X)
}

//go:noinline
func Do() {
	// pointCopy := ReturnCopy()
	// PrintCopy(pointCopy)

	pointPointer := ReturnPointer()
	Print(pointPointer)

	// println(pointPointer)
}

func main() {
	runtime.GOMAXPROCS(1)

	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	trace.Start(f)
	defer trace.Stop()

	Do()
}

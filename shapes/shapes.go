package shapes

import (
	"fmt"
	"math"
)

// Shape is anything that can report its area and perimeter (S1).
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle, Circle, Square and Triangle each implement Shape (S2).
type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

type Square struct {
	Side float64
}

type Triangle struct {
	SideA, SideB, SideC float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

// Area uses Heron's formula: sqrt(p*(p-a)*(p-b)*(p-c)), p = half the perimeter.
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

// shapeName returns the name of the concrete type behind a Shape.
func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}

// Run stores one shape of each kind in a []Shape and prints them (S3).
func Run() {
	shapeList := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println()
	fmt.Println("=== Shapes ===")
	for _, s := range shapeList {
		fmt.Printf("%-9s area: %6.2f  perimeter: %6.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}

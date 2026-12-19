package shapes

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{ Width, Height float64 }
type Circle struct{ Radius float64 }
type Square struct{ Side float64 }
type Triangle struct{ SideA, SideB, SideC float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	radicand := p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC)
	if t.SideA <= 0 || t.SideB <= 0 || t.SideC <= 0 || radicand < 0 {
		return 0
	}
	return math.Sqrt(radicand)
}

func Run() {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	fmt.Println("\n=== Shapes ===")
	for _, shape := range shapes {
		fmt.Printf("%-12T area: %6.2f   perimeter: %6.2f\n",
			shape, shape.Area(), shape.Perimeter())
	}
	fmt.Print("Press Enter to return to menu...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

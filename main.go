package main

import (
	"fmt"
	"golang_education/shape_interface")

func main() {
	var shapes []shape_interface.Shape
	shapes = append(
		shapes,
		shape_interface.Rectangle{Width: 10, Height: 5},
		shape_interface.Rectangle{Width: 20, Height: 10},
		shape_interface.Circle{Radius: 3},
		shape_interface.Circle{Radius: 3.5},
	)

	for index, shape := range shapes {
		fmt.Printf("Shape number %d has area %f\n", index+1, shape.Area())
	}
}

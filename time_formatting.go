package main

import (
	"fmt"
	"time"
)

func main() {
	// Mon Jan 2 15:04:05 MST 2006
	layout := "2006-01-02T15:04:05Z07:00"
	str := "2025-09-29T11:53:00Z"

	t, err := time.Parse(layout, str)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Time: ", t)

	str1 := "Jul 03, 2025 03:18 PM"
	layout1 := "Jan 02, 2006 03:04 PM"
	t1, err := time.Parse(layout1, str1)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Time: ", t1)
}

package main

import (
	"fmt"
	"time"
)

func main() {

	// 00:00:00 UTC on Jan 1, 1970 - starting point of the epoch
	now := time.Now()
	unixTime := now.Unix() // seconds since epoch
	fmt.Println("Unix time: ", unixTime)
	t := time.Unix(unixTime, 0) // convert unix time to time
	fmt.Println("Time: ", t)

}

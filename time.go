package main

import (
	"fmt"
	"time"
)

func main() {
	// current time
	now := time.Now()
	fmt.Println(now)

	//specific time
	specificTime := time.Date(2025, time.September, 29, 12, 0, 0, 0, time.UTC)
	fmt.Println(specificTime)

	// Parse time
	parsedTime, _ := time.Parse("2006-01-02", "2025-05-01")          // Mon Jan 2 15:04:05 MST 2006 - is specific format for parsing time
	parsedTime1, _ := time.Parse("06-01-02", "25-05-01")             // Mon Jan 2 15:04:05 MST 2006
	parsedTime2, _ := time.Parse("06-01-02 15-04", "25-05-01 12-00") // Mon Jan 2 15:04:05 MST 2006
	fmt.Println(parsedTime)
	fmt.Println(parsedTime1)
	fmt.Println(parsedTime2)

	// Formatting time
	t := time.Now()
	fmt.Println("formatted time: ", t.Format("Monday 02.01.06 15:04"))

	// Adding time
	oneDayLater := t.Add(time.Hour * 24)
	fmt.Println("one day later: ", oneDayLater)
	fmt.Println(oneDayLater.Weekday())

	// Rounding time
	fmt.Println(t.Round(time.Hour))

	// Location time
	loc, _ := time.LoadLocation("Poland")
	// convert this to the specific timezone
	t = t.In(loc)
	fmt.Println("time in Poland: ", t)

	// Truncate time, always rounds down to the nearest hour
	fmt.Println(t.Truncate(time.Hour))

	loc, _ = time.LoadLocation("America/New_York")

	//convert time to location
	tInNY:= time.Now().In(loc)
	fmt.Println("time in New York: ", tInNY)

	t1 := time.Date(2025, time.September, 29, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2025, time.September, 29, 18, 0, 0, 0, time.UTC)

	duration := t1.Sub(t2)
	fmt.Println("duration between t1 and t2: ", duration)

	// compare times
	fmt.Println(t1.Before(t2))

}

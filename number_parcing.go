package main

import (
	"fmt"
	"strconv"
	"reflect"
)


func main() {

	numStr := "12345"
	num, err := strconv.Atoi(numStr) // convert string to int
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Number:", num)
	fmt.Println("Type of num:", reflect.TypeOf(num))

	numistr, err := strconv.ParseInt(numStr, 10, 32) // convert string to int32
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Number:", numistr)
	fmt.Println("Type of numistr:", reflect.TypeOf(numistr))

	floatStr := "123.456"
	float, err := strconv.ParseFloat(floatStr, 64) // convert string to float64
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Float:", float)
	fmt.Println("Type of float:", reflect.TypeOf(float))

	binaryStr := "1011" // 11 in decimal, we read from right to left and each digit is a power of 2
	decimal, err := strconv.ParseInt(binaryStr, 2, 64) // convert binary string to decimal
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Decimal:", decimal)
	fmt.Println("Type of decimal:", reflect.TypeOf(decimal))


	hexStr := "FF" // 255 in decimal, we read from right to left and each digit is a power of 16
	hex, err := strconv.ParseInt(hexStr, 16, 64) // convert hex string to decimal
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Decimal:", hex)
	fmt.Println("Type of decimal:", reflect.TypeOf(hex))
}
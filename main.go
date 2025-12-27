package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello from Go!")
	fmt.Printf("Current time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	
	// Simple calculation
	numbers := []int{1, 2, 3, 4, 5}
	sum := 0
	for _, num := range numbers {
		sum += num
	}
	fmt.Printf("Sum of %v = %d\n", numbers, sum)
}

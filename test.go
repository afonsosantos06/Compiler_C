package main

import "fmt"

func main() {
	// binary search
	target := 9
	array := []int{1, 2, 3, 4, 5, 6, 7}
	for i, j := range array {
		if j == target {
			fmt.Printf("%d\n", i)
		}
	}
}
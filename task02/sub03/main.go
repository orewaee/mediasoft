package main

import (
	"fmt"
	"math/rand/v2"
)

const (
	N        int = 5
	M        int = 7
	MaxValue int = 100
)

func main() {
	used := make(map[int]struct{}, N*M)
	matrix := make([][]int, N)
	for i := range N {
		matrix[i] = make([]int, M)
		for j := range matrix[i] {
			for {
				v := rand.IntN(MaxValue)
				if _, ok := used[v]; !ok {
					used[v] = struct{}{}
					matrix[i][j] = v
					break
				}
			}
		}
	}

	for i := range matrix {
		for j := range matrix[i] {
			fmt.Printf("%-5d", matrix[i][j])
		}

		fmt.Println()
	}
}

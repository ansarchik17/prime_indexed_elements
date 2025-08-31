package main

import (
	"fmt"
	"math"
)

func main() {
	result := []int{1, 2, 3, 4, 5}
	fmt.Println(Solve(result))
}
func Solve(arr []int) int {
	sumPrimeIndices := 0
	for i := 0; i < len(arr); i++ {
		if IsPrime(i) {
			sumPrimeIndices += arr[i]
		}
	}
	return sumPrimeIndices
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

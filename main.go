package main

import (
	"fmt"
)

func IsPrime(target int) bool {
	if target == 2 {
		return true
	}
	if target%2 == 0 {
		return false
	}
	for num := 3; num*num <= target; num += 2 {
		if target%num == 0 {
			return false
		}
	}
	return true
}
func printPrimes(max int) {
	for num := 2; num < max+1; num++ {
		if IsPrime(num) {
			fmt.Println(num)
		}
	}
}

// don't edit below this line

func test(max int) {
	fmt.Printf("Primes up to %v:\n", max)
	printPrimes(max)
	fmt.Println("===============================================================")
}

func main() {
	test(10)
	test(20)
	test(30)
}

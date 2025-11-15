package main

import (
	"fmt"
	"strconv"
)

func fizzbuzz() {
	// ?
	for num := 1; num <= 100; num++ {
		text := strconv.Itoa(num)
		mod3 := num%3 == 0
		mod5 := num%5 == 0
		mod3_mod5 := mod3 && mod5
		if mod3_mod5 {
			text = "fizzbuzz"
		} else {
			if mod3 {
				text = "fizz"
			}
			if mod5 {
				text = "buzz"
			}
		}
		fmt.Println(text)
	}
}

// don't touch below this line

func main() {
	fizzbuzz()
}

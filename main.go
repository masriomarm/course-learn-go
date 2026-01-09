package main

import "fmt"

func createMatrix(rows, cols int) [][]int {
	// ?
	ret := make([][]int, rows)

	for row := 0; row < rows; row++ {
		tmp := make([]int, cols)
		for col := 0; col < cols; col++ {
			tmp[col] = row * col
		}
		ret[row] = tmp
	}
	return ret
}

func main() {
	fmt.Println(createMatrix(5, 5))
}

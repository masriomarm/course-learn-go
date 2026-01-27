package main

func concurrentFib(n int) []int {
	// ?
	ret := []int{}
	chn := make(chan int)

	go fibonacci(n, chn)

	for num := range chn {
		ret = append(ret, num)
	}
	return ret
}

// don't touch below this line

func fibonacci(n int, ch chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		ch <- x
		x, y = y, x+y
	}
	close(ch)
}

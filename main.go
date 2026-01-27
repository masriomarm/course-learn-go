package main

func countReports(numSentCh chan int) int {
	/* for {
	    v, ok := <-ch
	    if !ok {
	        break
	    }
	    // use v
	} */

	// ?
	ret := 0
	for val := range numSentCh {
		ret += val
	}
	return ret
}

// don't touch below this line

func sendReports(numBatches int, ch chan int) {
	for i := 0; i < numBatches; i++ {
		numReports := i*23 + 32%17
		ch <- numReports
	}
	close(ch)
}

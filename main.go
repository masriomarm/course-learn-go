package main

func getLast[T any](s []T) T {
	// ?
	var ret T
	length := len(s)
	if length > 0 {
		ret = s[length-1]
	}
	return ret
}

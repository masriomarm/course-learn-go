package main

func getNameCounts(names []string) map[rune]map[string]int {
	// Your code here
	ret := make(map[rune]map[string]int)
	for _, name := range names {
		first := []rune(name)[0]
		if ret[first] == nil {
			ret[first] = map[string]int{name: 1}
		} else {
			ret[first][name]++
		}
	}
	return ret
}

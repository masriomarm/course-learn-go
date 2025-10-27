package main

func reformat(message string, formatter func(string) string) string {
	result := formatter(message)
	result = formatter(result)
	result = formatter(result)
	return "TEXTIO: " + result
}

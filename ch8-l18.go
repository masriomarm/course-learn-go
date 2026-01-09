package main

func isUppercase(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isValidPassword(password string) bool {
	// ?
	if len(password) < 5 || len(password) > 12 {
		return false
	}

	hasDigit := false
	hasUpper := false
	for _, charPass := range password {
		if isUppercase(charPass) {
			hasUpper = true
		}
		if isDigit(charPass) {
			hasDigit = true
		}
		if hasDigit && hasUpper {
			return true
		}
	}
	return false
}

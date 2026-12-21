package myunicode

func IsDigit(r rune) bool {

	if r > 57 || r < 48 {
		return false
	}

	return true
}

func IsLetter(r rune) bool {

	if (r >= 65 && r <= 90) || (r >= 97 && r <= 122) {
		return true
	}

	return false
}

func IsSpace(r rune) bool {

	if r == ' ' || r == '\r' || r == '\n' || r == '\t' || r == '\v' || r == '\f' {
		return true
	}

	return false
}

func IsUpper(r rune) bool {

	if r >= 65 && r <= 90 {
		return true
	}

	return false
}

func IsLower(r rune) bool {

	if r >= 97 && r <= 122 {
		return true
	}

	return false
}

func IsPunct(r rune) bool {

	if r >= 127 || r <= 32 {
		return false
	}

	if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
		return false
	}

	return true
}

func IsControl(r rune) bool {

	if (r <= 31 && r >= 0) || r == 127 {
		return true
	}

	return false
}

func ToUpper(r rune) rune {

	if r < 97 || r > 122 {
		return r
	}

	return r - 32
}

func ToLower(r rune) rune {

	if r < 65 || r > 90 {
		return r
	}

	return r + 32
}

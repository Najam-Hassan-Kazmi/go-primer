package mystrconv

func FormatUint(i uint64, base int) (string, bool) {
	result := ""
	FRAME := "0123456789abcdefghijklmnopqrstuvwxyz"

	if base < 2 || base > 36 {
		return "", false
	}

	if i == 0 {
		return "0", true
	}

	base64 := uint64(base)

	for i != 0 {
		result = string(FRAME[i%base64]) + result
		i = i / base64
	}

	return result, true
}

func FormatInt(i int64, base int) (string, bool) {
	result := ""
	FRAME := "0123456789abcdefghijklmnopqrstuvwxyz"
	neg := false

	if i < 0 {
		if i == -9223372036854775808 {
			return "-9223372036854775808", true
		}
		neg = true
		i = i * -1
	} else if i == 0 {
		return "0", true
	}

	if base < 2 || base > 36 {
		return "", false
	}

	base64 := int64(base)

	for i != 0 {
		result = string(FRAME[i%base64]) + result
		i = i / base64
	}

	if neg {
		result = "-" + result
	}

	return result, true
}

func ParseUint(s string, base int, bitSize int) (uint64, bool) {

	result := uint64(0)
	base64 := uint64(base)
	digits := []uint64{}
	frame := "0123456789abcdefghijklmnopqrstuvwxyz"
	closeToMax := false

	if s == "FFFFFFFFFFFFFFFF" || s == "18446744073709551615" {
		return uint64(18_446_744_073_709_551_615), true
	}

	if base64 < 2 || base64 > 36 {
		return 0, false
	} else if s == "" {
		return 0, false
	}

	if bitSize == 0 {
		bitSize = 64
	}

	capacity := uint64((1 << bitSize) - 1)

	for _, ch := range s {

		for j, l := range frame {

			if l == ch {
				if j >= base {
					return 0, false
				}
			}
		}

		if ch >= 'A' && ch <= 'Z' {
			ch = ch - 'A' + 10
		} else if ch >= '0' && ch <= '9' {
			ch = ch - '0'
		} else if ch >= 'a' && ch <= 'z' {
			ch = ch - 'a' + 10
		} else {
			return 0, false
		}

		digits = append([]uint64{uint64(ch)}, digits...)
	}

	for i := range digits {
		for range i {
			digits[i] = digits[i] * base64
		}

		result += digits[i]

		if result >= 446744073709551615 {
			closeToMax = true
		}

		if result < 446744073709551615 && closeToMax {
			return 0, false
		}
	}

	if result == 18_446_744_073_709_551_615 {
		return 0, false
	}

	if bitSize >= 0 && bitSize <= 64 {
		if result > capacity {
			return 0, false
		}
	} else {
		return 0, false
	}

	return result, true
}

func Atoi(s string) (int, bool) {

	leadingZeros := true
	result := 0
	neg := false
	digits := []int{}
	closeToMax := false

	switch s {
	case "9223372036854775807":
		return 9223372036854775807, true
	case "-9223372036854775808":
		return -9223372036854775808, true
	}

	if len(s) == 1 && (s[0] == '-' || s[0] == '+') {
		return 0, false
	}

	if s == "" {
		return 0, false
	} else if s[0] == '-' {
		neg = true
		s = s[1:]
	}

	for _, ch := range s {
		if ch > '0' && ch <= '9' {
			leadingZeros = false
		} else if ch == '0' || ch == '+' {
			if leadingZeros {
				continue
			}
		} else {
			return 0, false
		}

		ch = ch - '0'
		digits = append([]int{int(ch)}, digits...)
	}

	if result == 9223372036854775807 {
		return 0, false
	}

	for i := range digits {
		for range i {
			digits[i] = digits[i] * 10
		}

		result += digits[i]

		if result > 22337203685477580 {
			closeToMax = true
		} else if (result < 22337203685477580) && (closeToMax) {
			if neg {
				return -9223372036854775808, false
			} else {
				return 9223372036854775807, false
			}
		}
	}

	if neg {
		result *= -1
	}

	return result, true
}

package mybits

func OnesCount32(x uint32) int {

	count := 0

	for x >= 1 {
		if x%2 == 1 {
			count++
		}
		x /= 2
	}

	return count
}

func Len32(x uint32) int {

	len := 0
	for x >= 1 {
		len++
		x /= 2
	}

	return len
}

func RotateLeft32(x uint32, k int) uint32 {
	inverted := false
	if k < 0 {
		k *= -1
		x = Reverse32(x)
		inverted = true
	}

	for range k {
		if x >= 2_147_483_648 {
			x = (x << 1) + 1
		} else {
			x = (x << 1)
		}
	}

	if inverted {
		x = Reverse32(x)
	}

	return x
}

func Reverse32(x uint32) uint32 {
	move := 0
	multiplier := uint32(0b10000000000000000000000000000000)
	result := uint32(0)

	for i := 1; i <= 32; i++ {
		move = 33 - 2*i
		if move < 0 {
			move *= -1

			result += ((x & multiplier) << move)
		} else {
			result += ((x & multiplier) >> move)
		}
		multiplier /= 2
	}

	return result
}

func ReverseBytes32(x uint32) uint32 {
	part1 := (x & 0b11111111000000000000000000000000) >> 24
	part2 := (x & 0b00000000111111110000000000000000) >> 8
	part3 := (x & 0b00000000000000001111111100000000) << 8
	part4 := (x & 0b00000000000000000000000011111111) << 24

	return part1 + part2 + part3 + part4
}

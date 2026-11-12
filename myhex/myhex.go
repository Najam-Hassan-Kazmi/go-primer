package myhex

func Encode(src []byte) []byte {

	hexTable := "0123456789abcdef"
	result := []byte{}

	for _, ch := range src {
		result = append(result, hexTable[ch>>4], hexTable[ch&15])
	}

	return result
}

func Decode(src []byte) ([]byte, bool) {

	result := []byte{}
	hexTable := "0123456789abcdef"

	if len(src) == 0 {
		return []byte{}, true
	} else if len(src)%2 != 0 {
		return nil, false
	}

	for i := 0; i < len(src); i = i + 2 {

		byte1, byte2 := 0, 0

		if src[i] > 64 && src[i] < 71 {
			src[i] += 32
		} else if !(src[i] > 47 && src[i] < 58) && !(src[i] > 96 && src[i] < 103) {
			return nil, false
		}

		if src[i+1] > 64 && src[i+1] < 71 {
			src[i+1] += 32
		} else if !(src[i+1] > 47 && src[i+1] < 58) && !(src[i+1] > 96 && src[i+1] < 103) {
			return nil, false
		}

		for j := range hexTable {
			if hexTable[j] == src[i] {
				byte1 = j
			}

			if hexTable[j] == src[i+1] {
				byte2 = j
			}
		}

		byteValue := byte(byte1*16 + byte2)

		result = append(result, byteValue)

	}
	return result, true
}

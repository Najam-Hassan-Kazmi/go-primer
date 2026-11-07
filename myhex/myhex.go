package myhex

func Encode(src []byte) []byte {

	result := []byte{}

	// if src == nil {
	// 	return []byte{}
	// }

	for _, ch := range src {

		hex := ""
		FRAME := "0123456789abcdef"

		if ch > 64 && ch < 91 {
			ch += 32
		} else if ch < 97 || ch > 122 {
			return nil
		}

		for ch != 0 {
			hex = string(FRAME[ch%16]) + hex
			ch /= 16
		}

		result = append(result, hex...)
	}

	return result
}

func Decode(src []byte) ([]byte, bool) {

	result := []byte{}
	FRAME := "0123456789abcdef"

	if len(src) == 0 {
		return nil, false
	}

	for i := 0; i < len(src); i = i + 2 {

		byte1, byte2 := 0, 0

		if src[i] > 64 && src[i] < 71 {
			src[i] += 32
		} else if !(src[i] > 47 && src[i] < 58) && !(src[i] > 97 && src[i] < 103) {
			return nil, false
		}

		for j := range FRAME {
			if FRAME[j] == src[i] {
				byte1 = j
			}

			if FRAME[j] == src[i+1] {
				byte2 = j
			}
		}

		byteValue := byte(byte1*16 + byte2)

		result = append(result, byteValue)

	}
	return result, true
}

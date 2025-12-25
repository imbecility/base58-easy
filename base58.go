package base58_easy

import "errors"

const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var reverse [256]int8

func init() {
	for i := range reverse {
		reverse[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		reverse[alphabet[i]] = int8(i)
	}
}

// EncodeBase58ToString кодирует байты в Base58 с помощью алфавита Биткоина
func EncodeBase58ToString(src []byte) string {
	if len(src) == 0 {
		return ""
	}

	// счетчик ведущих нулей
	zeros := 0
	for zeros < len(src) && src[zeros] == 0 {
		zeros++
	}

	// безопасная верхняя граница base58, чтобы буфер точно поместил результат
	maxLen := len(src)*138/100 + 2
	buf := make([]byte, maxLen)

	// создание копии буфера
	tmp := make([]byte, len(src))
	copy(tmp, src)

	i := maxLen

	// base256 -> base58
	for {
		allZero := true
		for _, b := range tmp {
			if b != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			break
		}

		var remainder int
		for j := 0; j < len(tmp); j++ {
			acc := int(tmp[j]) + remainder*256
			tmp[j] = byte(acc / 58)
			remainder = acc % 58
		}

		i--
		buf[i] = alphabet[remainder]
	}

	// добваление ведущих нулей
	for z := 0; z < zeros; z++ {
		i--
		buf[i] = alphabet[0]
	}

	return string(buf[i:])
}

// DecodeBase58String декодирует строку Base58 в байты
func DecodeBase58String(s string) ([]byte, error) {
	if len(s) == 0 {
		return []byte{}, nil
	}

	// символы в числа base58
	digits := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		v := reverse[s[i]]
		if v < 0 {
			return nil, errors.New("base58: некорректный символ '" + string(s[i]) + "'")
		}
		digits[i] = byte(v)
	}

	// подсчет ведущих нулей
	zeros := 0
	for zeros < len(digits) && digits[zeros] == 0 {
		zeros++
	}

	maxLen := len(s)
	buf := make([]byte, maxLen)

	i := maxLen

	// base58 -> base256
	for {
		allZero := true
		for _, b := range digits {
			if b != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			break
		}

		var remainder int
		for j := 0; j < len(digits); j++ {
			acc := int(digits[j]) + remainder*58
			digits[j] = byte(acc / 256)
			remainder = acc % 256
		}

		i--
		buf[i] = byte(remainder)
	}

	// добавление ведущих нулей
	for z := 0; z < zeros; z++ {
		i--
		buf[i] = 0
	}

	return buf[i:], nil
}

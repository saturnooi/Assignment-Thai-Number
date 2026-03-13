package thainum

import (
	"errors"
	"strings"
	"sync"
)

var ErrInvalidNumber = errors.New("thainum: invalid number")

var digitText = [...]string{
	"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่",
	"ห้า", "หก", "เจ็ด", "แปด", "เก้า",
}

var scaleText = [...]string{
	"", "ล้าน", "ล้านล้าน",
}

var builderPool = sync.Pool{
	New: func() interface{} {
		return new(strings.Builder)
	},
}

const MaxSupportedNumber = 99_999_999_999_999

func ReadThaiNumber(input string) (string, error) {
	n, err := parseInput(input)
	if err != nil {
		return "", err
	}

	if n == 0 {
		return digitText[0], nil
	}

	var groups [3]int
	var count int
	const base = 1_000_000
	temp := n
	for temp > 0 {
		groups[count] = int(temp % base)
		temp /= base
		count++
	}

	b := builderPool.Get().(*strings.Builder)
	b.Reset()
	b.Grow(128)
	defer builderPool.Put(b)

	for i := count - 1; i >= 0; i-- {
		val := groups[i]
		if val == 0 {
			continue
		}

		hasPrefix := b.Len() > 0
		
		// 100,000
		if d := val / 100000; d > 0 {
			b.WriteString(digitText[d])
			b.WriteString("แสน")
		}
		// 10,000
		if d := (val / 10000) % 10; d > 0 {
			b.WriteString(digitText[d])
			b.WriteString("หมื่น")
		}
		// 1,000
		if d := (val / 1000) % 10; d > 0 {
			b.WriteString(digitText[d])
			b.WriteString("พัน")
		}
		// 100
		if d := (val / 100) % 10; d > 0 {
			b.WriteString(digitText[d])
			b.WriteString("ร้อย")
		}
		// 10
		if d := (val / 10) % 10; d > 0 {
			if d == 1 {
				b.WriteString("สิบ")
			} else if d == 2 {
				b.WriteString("ยี่สิบ")
			} else {
				b.WriteString(digitText[d])
				b.WriteString("สิบ")
			}
		}
		// 1
		if d := val % 10; d > 0 {
			if d == 1 && (val > 1 || hasPrefix) {
				b.WriteString("เอ็ด")
			} else {
				b.WriteString(digitText[d])
			}
		}

		if i < len(scaleText) {
			b.WriteString(scaleText[i])
		}
	}

	return b.String(), nil
}

func parseInput(s string) (int64, error) {
	if len(s) == 0 {
		return 0, ErrInvalidNumber
	}

	var res int64
	var foundDigit bool
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ',' {
			continue
		}
		if c < '0' || c > '9' {
			return 0, ErrInvalidNumber
		}
		digit := int64(c - '0')

		if res > (MaxSupportedNumber-digit)/10 {
			return 0, ErrInvalidNumber
		}
		res = res*10 + digit
		foundDigit = true
	}

	if !foundDigit {
		return 0, ErrInvalidNumber
	}
	return res, nil
}

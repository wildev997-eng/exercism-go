package cryptosquare

import (
	"math"
	"strings"
)

func Encode(pt string) string {
	var sb strings.Builder

	for _, content := range strings.ToLower(pt) {
		if (content >= 'a' && content <= 'z') ||
			(content >= '0' && content <= '9') {
			sb.WriteRune(content)
		}
	}

	normalize := sb.String()

	if len(normalize) == 0 {
		return ""
	}

	c := int(math.Ceil(math.Sqrt(float64(len(normalize)))))
	r := int(math.Ceil(float64(len(normalize)) / float64(c)))

	sb.Reset()

	for col := 0; col < c; col++ {
		if col > 0 {
			sb.WriteByte(' ')
		}

		for row := 0; row < r; row++ {
			index := row*c + col

			if index < len(normalize) {
				sb.WriteByte(normalize[index])
			} else {
				sb.WriteByte(' ')
			}
		}
	}

	return sb.String()
}

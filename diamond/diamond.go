package diamond

import (
	"errors"
	"strings"
)

func Gen(char byte) (string, error) {
	if char < 'A' || char > 'Z' {
		return "", errors.New("invalid character")
	}

	if char == 'A' {
		return "A", nil
	}

	maxLevel := int(char - 'A')

	var sb strings.Builder

	for level := 0; level <= maxLevel; level++ {
		outer := strings.Repeat(" ", maxLevel-level)
		letter := string(rune('A' + level))

		if level == 0 {
			row := outer + letter + outer
			sb.WriteString(row)
			sb.WriteString("\n")
			continue
		}

		inner := strings.Repeat(" ", 2*level-1)
		row := outer + letter + inner + letter + outer
		sb.WriteString(row)
		sb.WriteString("\n")
	}

	for level := maxLevel - 1; level >= 0; level-- {
		outer := strings.Repeat(" ", maxLevel-level)
		letter := string(rune('A' + level))

		if level == 0 {
			row := outer + letter + outer
			sb.WriteString(row)
			continue
		}

		inner := strings.Repeat(" ", 2*level-1)
		row := outer + letter + inner + letter + outer
		sb.WriteString(row)
		sb.WriteString("\n")

	}

	return sb.String(), nil
}

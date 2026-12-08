package render

import (
	"strings"
	"unicode/utf8"
)

func blockWidth(lines []string) int {
	maxWidth := 0
	for _, l := range lines {
		if w := utf8.RuneCountInString(l); w > maxWidth {
			maxWidth = w
		}
	}
	return maxWidth
}
func ConcatHorizontal(blocks ...[]string) string {
	RowCount := 0
	Widths := make([]int, len(blocks))

	for i, b := range blocks {
		if len(b) > RowCount {
			RowCount = len(b)
		}
		Widths[i] = blockWidth(b)
	}

	rows := make([]string, RowCount)
	for r := range RowCount {
		var sb strings.Builder
		var line string
		for i, b := range blocks {
			topPadding := (RowCount - len(b)) / 2

			if r >= topPadding && r < topPadding+len(b) {
				line = b[r-topPadding]
				line += strings.Repeat(" ", Widths[i]-utf8.RuneCountInString(line))
			} else {
				line = strings.Repeat(" ", Widths[i])
			}

			sb.WriteString(line)
		}
		rows[r] = strings.TrimRight(sb.String(), " ")
	}
	return strings.Join(rows, "\n")
}

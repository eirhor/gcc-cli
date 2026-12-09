package table

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

type Column[T any] struct {
	Header   string
	MaxWidth int
	Value    func(T) string
}

func Print[T any](writer io.Writer, cols []Column[T], rows []T) {
	if len(cols) == 0 {
		return
	}

	texts := make([][][]string, len(rows)+1)
	widths := []int{}

	for _, col := range cols {
		texts[0] = append(texts[0], splitByWidth(col.Header, col.MaxWidth))
		width := clampWidth(col.Header, col.MaxWidth)

		for i, row := range rows {
			value := col.Value(row)
			texts[i+1] = append(texts[i+1], splitByWidth(value, col.MaxWidth))

			rowWidth := clampWidth(value, col.MaxWidth)

			width = max(width, rowWidth)
		}

		widths = append(widths, width)
	}

	printBorder(writer, widths, "-")
	printRow(writer, texts[0], widths)
	printBorder(writer, widths, "-")

	wrapped := false
	for _, row := range texts[1:] {
		for _, col := range row {
			wrapped = len(col) > 1

			if wrapped {
				break
			}
		}

		if wrapped {
			break
		}
	}

	for i := 1; i < len(texts); i++ {
		if wrapped && i > 1 {
			printBorder(writer, widths, ".")
		}

		printRow(writer, texts[i], widths)
	}

	printBorder(writer, widths, "-")
}

func printBorder(writer io.Writer, widths []int, fill string) {
	var border strings.Builder
	border.WriteString("|")

	for _, width := range widths {
		border.WriteString(strings.Repeat(fill, width+2))
		border.WriteString("|")
	}

	fmt.Fprintln(writer, border.String())
}

func printRow(writer io.Writer, texts [][]string, widths []int) {
	height := 0
	for _, col := range texts {
		height = max(height, len(col))
	}

	for line := 0; line < height; line++ {
		fmt.Fprint(writer, "|")

		for i, col := range texts {
			text := ""
			if line < len(col) {
				text = col[line]
			}

			fmt.Fprintf(writer, " %-*s |", widths[i], text)
		}

		fmt.Fprintln(writer)
	}
}

func splitByWidth(s string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{s}
	}

	r := []rune(s)
	parts := make([]string, 0, (len(r)+maxWidth-1)/maxWidth)

	for {
		r = []rune(strings.TrimLeft(string(r), " "))
		if len(r) <= maxWidth {
			break
		}

		parts = append(parts, strings.TrimSpace(string(r[:maxWidth])))
		r = r[maxWidth:]
	}
	return append(parts, string(r))
}

func clampWidth(s string, maxWidth int) int {
	w := utf8.RuneCountInString(s)
	if maxWidth > 0 && w > maxWidth {
		return maxWidth
	}

	return w
}

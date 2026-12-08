package table

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

type Column[T any] struct {
	Header string
	Value  func(T) string
}

func Print[T any](writer io.Writer, cols []Column[T], rows []T) {
	if len(cols) == 0 {
		return
	}

	texts := [][]string{}
	widths := []int{}

	for i, col := range cols {
		texts = append(texts, []string{col.Header})

		for _, row := range rows {
			texts[i] = append(texts[i], col.Value(row))
		}

		width := 0
		for _, row := range texts[i] {
			width = max(width, utf8.RuneCountInString(row))
		}

		widths = append(widths, width)
	}

	printBorder(writer, widths)
	printRow(writer, texts, widths, 0)
	printBorder(writer, widths)

	for i := 1; i < len(texts[0]); i++ {
		printRow(writer, texts, widths, i)
	}

	printBorder(writer, widths)
}

func printBorder(writer io.Writer, widths []int) {
	var border strings.Builder
	border.WriteString("|")

	for _, width := range widths {
		border.WriteString(strings.Repeat("-", width+2))
		border.WriteString("|")
	}

	fmt.Fprintln(writer, border.String())
}

func printRow(writer io.Writer, texts [][]string, widths []int, index int) {
	fmt.Fprint(writer, "|")

	for i, col := range texts {
		row := col[index]
		width := widths[i]

		fmt.Fprintf(writer, " %-*s |", width, row)
	}

	fmt.Fprintln(writer)
}

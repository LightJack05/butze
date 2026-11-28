package util

import (
	"fmt"
	"io"
)

func PrintIfNotQuiet(quiet bool, stream io.Writer, format string, args ...any) {
	if !quiet {
		fmt.Fprintf(stream, format, args...)
	}
}

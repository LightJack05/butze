package util

import (
	"fmt"
	"io"
	"os"
)

// OutputLevel controls which messages are printed. It is set once from the
// global --quiet/--verbose flags before a command runs.
type OutputLevel int

const (
	// OutputQuiet hides progress messages and the output of invoked commands.
	OutputQuiet OutputLevel = iota
	// OutputNormal shows progress messages.
	OutputNormal
	// OutputVerbose additionally shows debug messages.
	OutputVerbose
)

var outputLevel = OutputNormal

func SetOutputLevel(level OutputLevel) {
	outputLevel = level
}

func IsQuiet() bool {
	return outputLevel == OutputQuiet
}

func IsVerbose() bool {
	return outputLevel == OutputVerbose
}

// Progress prints a progress message to stdout, unless --quiet is set.
// A trailing newline is added.
func Progress(format string, args ...any) {
	printAtLevel(OutputNormal, os.Stdout, "", format, args...)
}

// ProgressErr prints a progress message to stderr, unless --quiet is set.
// A trailing newline is added.
func ProgressErr(format string, args ...any) {
	printAtLevel(OutputNormal, os.Stderr, "", format, args...)
}

// Debug prints a debug message to stdout, only if --verbose is set.
// A trailing newline is added.
func Debug(format string, args ...any) {
	printAtLevel(OutputVerbose, os.Stdout, "DEBUG: ", format, args...)
}

// DebugErr prints a debug message to stderr, only if --verbose is set.
// A trailing newline is added.
func DebugErr(format string, args ...any) {
	printAtLevel(OutputVerbose, os.Stderr, "DEBUG: ", format, args...)
}

func printAtLevel(minLevel OutputLevel, stream io.Writer, prefix, format string, args ...any) {
	if outputLevel < minLevel {
		return
	}
	fmt.Fprintf(stream, prefix+format+"\n", args...)
}

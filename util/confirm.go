package util

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// IsUserYesNoDefaultYes asks a yes/no question; an empty answer counts as yes.
// The question should end in "[Y/n] ".
func IsUserYesNoDefaultYes(questionFormat string, args ...any) bool {
	return askYesNo(true, questionFormat, args...)
}

// IsUserYesNoDefaultNo asks a yes/no question; an empty answer counts as no.
// Use it for destructive operations. The question should end in "[y/N] ".
func IsUserYesNoDefaultNo(questionFormat string, args ...any) bool {
	return askYesNo(false, questionFormat, args...)
}

// askYesNo prints the question and returns the answer, or defaultAnswer if the
// answer is empty.
func askYesNo(defaultAnswer bool, questionFormat string, args ...any) bool {
	fmt.Printf(questionFormat, args...)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "":
		return defaultAnswer
	case "y", "yes":
		return true
	default:
		return false
	}
}

package util

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func IsUserYesNo(questionFormat string, args ...any) bool {
	fmt.Printf(questionFormat, args...)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer != "" && answer != "y" && answer != "yes" {
		return false
	}
	return true
}

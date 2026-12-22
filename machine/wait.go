package machine

import (
	"fmt"
	"time"
)

// MachinePollIntervall is how often Wait checks the machine.
const MachinePollIntervall = time.Second * 1

// Wait blocks until the machine reports an IP. It has no timeout.
func Wait(name string) error {
	for {
		statResult, err := Stat(name)
		if err != nil {
			return fmt.Errorf("error checking machine state: %w", err)
		}
		if len(statResult.IPs) > 0 {
			return nil
		}
		time.Sleep(MachinePollIntervall)
	}
}

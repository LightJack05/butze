package machine

import (
	"fmt"
	"time"
)

const MachinePollIntervall = time.Second * 1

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

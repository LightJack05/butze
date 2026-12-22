package cli

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/LightJack05/butze/generation"
)

// Run prints the image's generations and when they were built.
func (c *GenerationsListCmd) Run() error {
	w := tabwriter.NewWriter(os.Stdout, 2, 0, 2, ' ', 0)
	fmt.Fprintln(w, "GENERATION\tBUILT ON")

	generations, err := generation.List(c.Image)
	if err != nil {
		return fmt.Errorf("failed to list generations for image %s: %w", c.Image, err)
	}
	for _, generation := range generations {
		timestamp, err := getTimeFromTimestamp(generation)
		if err != nil {
			return fmt.Errorf("failed to determine generation build time: %w", err)
		}
		fmt.Fprintf(w, "%s\t%s\n", generation, timestamp.Format(time.DateTime))
	}
	w.Flush()
	return nil
}

// getTimeFromTimestamp parses a generation name, a Unix timestamp, into a time.
func getTimeFromTimestamp(timestamp string) (time.Time, error) {
	timestampInt, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return time.Now(), fmt.Errorf("cannot parse timestamp: %w", err)
	}
	return time.Unix(timestampInt, 0), nil
}

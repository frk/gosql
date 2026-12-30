// The gosql command generates methods that execute
// SQL queries described by Go structs. Run "gosql -h" for its flags.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/frk/gosql/v2/cmd/internal/command"
	"github.com/frk/gosql/v2/cmd/internal/errors"
)

func main() {
	// see https://no-color.org
	errors.NoColor = os.Getenv("NO_COLOR") != "" || !isTerminal(os.Stderr)

	if err := command.Run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

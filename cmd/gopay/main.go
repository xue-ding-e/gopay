// Command gopay provides a small, machine-readable operator CLI for the
// maintained payment providers.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-pay/gopay/internal/gopaycli"
)

func main() {
	if err := gopaycli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "gopay:", err)
		os.Exit(2)
	}
}

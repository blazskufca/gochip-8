package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: %s [rom|path]\n       %s -list", os.Args[0], os.Args[0])
	}

	if len(os.Args) == 2 && os.Args[1] == "-list" {
		fmt.Print(romList())
		return nil
	}

	p, err := newPlatform()
	if err != nil {
		return err
	}
	defer p.close()

	if len(os.Args) == 2 {
		if err := p.start(os.Args[1]); err != nil {
			return err
		}
	}

	return p.run()
}

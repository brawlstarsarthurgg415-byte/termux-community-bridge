package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/brawlstarsarthurgg415-byte/termux-community-bridge/internal/doctor"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "doctor":
		fs := flag.NewFlagSet("doctor", flag.ExitOnError)
		asJSON := fs.Bool("json", false, "print JSON")
		_ = fs.Parse(os.Args[2:])
		report := doctor.Run()
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(report); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
		doctor.Print(os.Stdout, report)
	case "version":
		fmt.Println("termux-community-bridge 0.1.0")
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println("Termux Community Bridge")
	fmt.Println("Usage: tcb doctor [--json] | version | help")
}

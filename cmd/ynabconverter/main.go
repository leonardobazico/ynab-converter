package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	cashAppCmd := flag.NewFlagSet("cashapp", flag.ExitOnError)
	cashAppFile := cashAppCmd.String("file", "", "(required) path to CashApp csv file")

	cobeeCmd := flag.NewFlagSet("cobee", flag.ExitOnError)
	cobeeFile := cobeeCmd.String("file", "", "(required) path to a Cobee transactions screenshot")
	cobeeDate := cobeeCmd.String("date", "", "date (YYYY-MM-DD) of transactions above the screenshot's first date header")

	command := getCommandString()

	switch command {
	case "cashapp":
		cashApp(cashAppCmd, cashAppFile)
	case "cobee":
		cobeeScreenshot(cobeeCmd, cobeeFile, cobeeDate)
	default:
		fmt.Fprintf(os.Stderr, "Commands available: cashapp, cobee")
		os.Exit(1)
	}
}

func getCommandString() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}

	return ""
}

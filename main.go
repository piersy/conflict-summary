package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Define flags
	contextLines := flag.Int("c", 5, "number of context lines before and after each conflict")
	flag.IntVar(contextLines, "context", 5, "number of context lines before and after each conflict")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <path>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Generate markdown summaries of git merge conflicts.\n\n")
		fmt.Fprintf(os.Stderr, "Arguments:\n")
		fmt.Fprintf(os.Stderr, "  path    Path to a git repository directory or a specific file\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Check for required path argument
	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	path := flag.Arg(0)

	// Process the path
	files, err := ProcessPath(path, *contextLines)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Check if any conflicts were found
	if len(files) == 0 {
		// No output if no conflicts found
		os.Exit(0)
	}

	// Generate and output markdown
	output := FormatMarkdown(files, *contextLines)
	fmt.Print(output)
}

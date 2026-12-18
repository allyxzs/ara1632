package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func usage() {
	fmt.Println("Usage: ara1632 [demo|log <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]")
}

func main() {
	args := os.Args[1:]
	lang := "en"
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	if len(rest) == 0 {
		usage()
		return
	}
	switch rest[0] {
	case "--version", "version":
		fmt.Println("ara1632 1.0.0")
	case "demo":
		fmt.Print(DemoText(lang))
	case "log", "analyze":
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "missing file")
			os.Exit(2)
		}
		data, err := os.ReadFile(rest[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Analyze(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	case "grafico":
		path := ""
		if len(rest) > 1 {
			path = rest[1]
		}
		if err := WriteChart(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

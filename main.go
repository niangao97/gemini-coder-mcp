package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/niangao97/gemini-coder-mcp/internal/app"
	"github.com/niangao97/gemini-coder-mcp/internal/version"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Printf("%s %s\n", version.Name, version.Version)
			return
		case "doctor":
			if err := app.Doctor(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "help", "-h", "--help":
			printHelp()
			return
		}
	}

	fs := flag.NewFlagSet(version.Name, flag.ExitOnError)
	workspace := fs.String("workspace", "", "project workspace directory")
	port := fs.Int("port", 0, "local HTTP port (default 8765, auto-fallback if busy)")
	noBrowser := fs.Bool("no-browser", false, "do not open the local dashboard in a browser")
	lang := fs.String("lang", "", "UI language: zh or en")
	_ = fs.Parse(os.Args[1:])

	application, err := app.New(app.Options{
		Workspace: *workspace,
		Port:      *port,
		NoBrowser: *noBrowser,
		Lang:      *lang,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := application.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`%s %s

Usage:
  %s [--workspace DIR] [--port 8765] [--no-browser] [--lang zh|en]
  %s version
  %s doctor

Double-click the binary or run it with no subcommand to start the local
dashboard and MCP server.
`, version.Name, version.Version, version.Name, version.Name, version.Name)
}

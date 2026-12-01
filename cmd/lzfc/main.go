package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lizzardsh/lzfc-file-converter/internal/common"
	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	_ "github.com/lizzardsh/lzfc-file-converter/internal/converter/docs"
	_ "github.com/lizzardsh/lzfc-file-converter/internal/converter/image"
	"github.com/lizzardsh/lzfc-file-converter/internal/shell"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "convert":
		return runConvert(args[1:], stderr)
	case "targets":
		return runTargets(args[1:], stdout, stderr)
	case "register-classic":
		return runRegisterClassic(args[1:], stderr)
	case "unregister-classic":
		if err := shell.UnregisterClassic(); err != nil {
			fmt.Fprintf(stderr, "unregister failed: %v\n", err)
			return 1
		}
		return 0
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "lzfc %s\n", version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runConvert(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	to := fs.String("to", "", "target format (png, jpg, svg, txt, pdf, docx)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *to == "" || fs.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: lzfc convert --to <format> <file> [file...]")
		return 2
	}

	exitCode := 0
	for _, path := range fs.Args() {
		if _, err := converter.ConvertFile(path, *to); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			exitCode = 1
		}
	}
	return exitCode
}

func runTargets(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: lzfc targets <file>")
		return 2
	}
	srcFmt := common.FormatFromPath(args[0])
	targets := common.ValidTargets(srcFmt)
	if len(targets) == 0 {
		return 1
	}
	for _, t := range targets {
		fmt.Fprintln(stdout, t)
	}
	return 0
}

func runRegisterClassic(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("register-classic", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dllPath := fs.String("dll", "", "path to lzfc_shell.dll (defaults to binary directory)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	resolved := *dllPath
	if resolved == "" {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintf(stderr, "locate executable: %v\n", err)
			return 1
		}
		resolved = filepath.Join(filepath.Dir(exe), "lzfc_shell.dll")
	}
	if _, err := os.Stat(resolved); err != nil {
		fmt.Fprintf(stderr, "shell extension DLL not found at %q: %v\n", resolved, err)
		return 1
	}
	if err := shell.RegisterClassic(resolved); err != nil {
		fmt.Fprintf(stderr, "register failed: %v\n", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "LZFC - Lightweight File Converter")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  lzfc convert --to <format> <file> [file...]")
	fmt.Fprintln(w, "  lzfc targets <file>")
	fmt.Fprintln(w, "  lzfc register-classic [--dll <path>]")
	fmt.Fprintln(w, "  lzfc unregister-classic")
	fmt.Fprintln(w, "  lzfc version")
}

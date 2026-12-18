
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var titles = map[string]string{
	"en": "ARA 1568 — Academic Integrity Guide (demo, 2026-12-18)",
	"pt": "ARA 1568 — Guia de Integridade Acadêmica (demo, 2026-12-18)",
	"es": "ARA 1568 — Guía de Integridad Académica (demo, 2026-12-18)",
}

func printReport(r Result, lang string) {
	fmt.Println(titles[lang])
	for _, it := range r.Items {
		line := fmt.Sprintf("- %s  score %g  %s", it.Name, it.Score, it.Status)
		if len(it.Flags) > 0 {
			line += "  [" + strings.Join(it.Flags, ", ") + "]"
		}
		fmt.Println(line)
	}
	s := r.Summary
	fmt.Printf("%d items · average %g · flagged %d · top %s\n", s.Count, s.AverageScore, s.Flagged, s.Top)
	fmt.Println("next: " + strings.Join(s.Recommendations, ", "))
}

func main() {
	args := os.Args[1:]
	lang := "en"
	asJSON := false
	rest := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			if _, ok := titles[args[i+1]]; ok {
				lang = args[i+1]
			}
			i++
		} else if args[i] == "--json" {
			asJSON = true
		} else {
			rest = append(rest, args[i])
		}
	}
	cmd := "demo"
	if len(rest) > 0 {
		cmd = rest[0]
	}
	emit := func(r Result) {
		if asJSON {
			raw, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(raw))
		} else {
			printReport(r, lang)
		}
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1568 1.0.0")
	case "help", "--help":
		fmt.Println("ARA 1568 · Academic Integrity Guide 1.0.0\nUsage: ./bin/ara1568 demo|review <file.json>|grafico [out.svg]|serve|--version [--lang en|pt|es] [--json]\nLocal only at http://127.0.0.1:15680/")
	case "demo":
		emit(Demo())
	case "review":
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1568 review exemplo/works.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(rest[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var req reviewRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "error: invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Review(req.Works)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		emit(res)
	case "grafico":
		out := "assets/grafico.svg"
		if len(rest) > 1 {
			out = rest[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}

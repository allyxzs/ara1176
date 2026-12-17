package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1176 — Neurodiversity Guide (demo, 2026-12-17)",
		"pt": "ARA 1176 — Guia de Neurodiversidade (demo, 2026-12-17)",
		"es": "ARA 1176 — Guía de Neurodiversidad (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	for _, c := range s.Heat {
		if c.Value > 0 {
			fmt.Printf("- %-7s %-14s intensity %2d\n", c.Context, c.Need, c.Value)
		}
	}
	fmt.Printf("coverage %d%% (%s) · %d requests · top recommendations:", s.Score, s.Level, s.Count)
	for i, it := range s.Items {
		if i >= 4 {
			break
		}
		fmt.Printf(" %s(%.0f)", it.Name, it.Value)
	}
	fmt.Println()
	fmt.Println("Note: it does not diagnose; it only organizes accommodations to discuss.")
}
func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1176 1.0.0")
	case "demo":
		s, err := Analyze(DemoRequests())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "guide", "guiar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1176 guide exemplo/pedidos.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req guideRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Requests)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRequests())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}

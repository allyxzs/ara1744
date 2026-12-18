
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func dictFor(lang string) map[string]string {
	var all map[string]map[string]string
	_ = json.Unmarshal([]byte(DicionariosJSON), &all)
	if d, ok := all[lang]; ok {
		return d
	}
	return all["en"]
}

func show(result Result, lang string) {
	d := dictFor(lang)
	fmt.Println("ARA 1744 Mountaineering Planner — " + d["slogan"])
	for i, m := range result.Metrics {
		fmt.Printf("%s: %s%s\n", Labels[i], fnum(m.V), m.Suffix)
	}
	fmt.Println("verdict: " + result.Verdict + " — " + d["v_"+result.Verdict])
	fmt.Println(d["note"])
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			filtered = append(filtered, args[i])
		}
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "--lang must be en|pt|es")
		os.Exit(2)
	}
	cmd := "demo"
	if len(filtered) > 0 {
		cmd = filtered[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1744 1.0.0")
	case "demo":
		fmt.Println("demo (fictional data, 2026-12-18)")
		result, err := Analyze(Demo)
		if err != nil { fatal(err) }
		show(result, lang)
	case "plan":
		if len(filtered) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1744 plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(filtered[1])
		if err != nil { fatal(err) }
		var in Input
		if err := json.Unmarshal(data, &in); err != nil { fatal(err) }
		result, err := Analyze(in)
		if err != nil { fatal(err) }
		show(result, lang)
	case "grafico":
		result, _ := Analyze(Demo)
		svg := GraficoSVG(result)
		if len(filtered) > 1 {
			if err := os.WriteFile(filtered[1], []byte(svg), 0o644); err != nil { fatal(err) }
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := Serve(); err != nil { fatal(err) }
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1744 demo|plan <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

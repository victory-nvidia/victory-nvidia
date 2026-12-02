package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	cfg := flag.String("config", "configs/victory_rtx.ini", "Path to RTX ini profile")
	flag.Parse()

	dir := os.Getenv("VICTORY_DLSS_DIR")
	if dir == "" {
		fmt.Fprintln(os.Stderr, "VICTORY_DLSS_DIR is unset; point it to Streamline lib/Windows_x86_64/rel")
		os.Exit(2)
	}
	for _, name := range []string{"nvngx_dlss.dll", "sl.interposer.dll"} {
		full := filepath.Join(dir, name)
		info, err := os.Stat(full)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Missing %s in %s: %v
", name, dir, err)
			os.Exit(1)
		}
		fmt.Printf("OK %-20s %6d KB
", name, info.Size()/1024)
	}
	if _, err := os.Stat(*cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Config missing: %s
", *cfg)
		os.Exit(1)
	}
	fmt.Printf("OK config profile: %s
", *cfg)
}

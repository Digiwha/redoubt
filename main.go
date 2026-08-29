// Command redoubt is a single-binary, offline-first disaster-prep
// inventory/logistics manager. See brief.md for the full project brief.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"redoubt/internal/config"
	"redoubt/internal/db"
	"redoubt/internal/server"
	"redoubt/internal/settings"
	"redoubt/web"
)

// version, commit, and date are set via -ldflags at release-build time by
// goreleaser (see .goreleaser.yaml), which by default targets exactly
// these var names in package main. They keep their zero-value defaults
// below for a plain `go build`/`go run` with no ldflags injected.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if versionRequested(os.Args[1:]) {
		fmt.Printf("redoubt %s (commit %s, built %s)\n", version, commit, date)
		return
	}

	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer database.Close()

	if err := settings.NewStore(database).EnsureSeed(cfg.HouseholdSize, cfg.Units); err != nil {
		log.Fatalf("settings: %v", err)
	}

	web.SetVersion(version)
	handler := server.New(database)

	addr := fmt.Sprintf("%s:%d", cfg.Bind, cfg.Port)
	url := fmt.Sprintf("http://%s", addr)
	// A bind address other than localhost means the intended access point
	// may be a different host's URL than what we'd print here, so only
	// substitute in the friendly "localhost" form when we actually bound
	// to it.
	displayURL := url
	if cfg.Bind == "0.0.0.0" {
		displayURL = fmt.Sprintf("http://localhost:%d", cfg.Port)
	}

	fmt.Printf("Redoubt is running at %s\n", displayURL)

	if !cfg.NoBrowser {
		if err := openBrowser(displayURL); err != nil {
			fmt.Printf("(could not launch a browser automatically: %v)\n", err)
			fmt.Printf("Open %s manually.\n", displayURL)
		}
	}

	log.Fatal(http.ListenAndServe(addr, handler))
}

// versionRequested reports whether -version (or --version) was passed
// anywhere in args. A direct scan (rather than a FlagSet) is used so it
// works regardless of where -version falls relative to other flags like
// -port that it doesn't otherwise know about, and before a config
// file/database exist.
func versionRequested(args []string) bool {
	for _, a := range args {
		if a == "-version" || a == "--version" {
			return true
		}
	}
	return false
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/database"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: migrate <up|down|status|seed> [--count=N]")
		os.Exit(1)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	count := fs.Int("count", 0, "optional extra synthetic work items to seed (100, 1000, 10000, 100000)")
	dir := fs.String("dir", "", "override migrations directory")
	_ = fs.Parse(os.Args[2:])

	cfg, err := configuration.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}
	migDir := cfg.MigrationsDir
	if *dir != "" {
		migDir = *dir
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL, 4, 1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "database error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	switch cmd {
	case "up":
		ran, err := database.MigrateUp(ctx, pool, migDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "migrate up failed: %v\n", err)
			os.Exit(1)
		}
		if len(ran) == 0 {
			fmt.Println("No pending migrations.")
		} else {
			fmt.Printf("Applied %d migration(s): %s\n", len(ran), strings.Join(ran, ", "))
		}
	case "down":
		if !cfg.IsDevOrTest() {
			fmt.Fprintln(os.Stderr, "refusing to run migrate down outside development/testing")
			os.Exit(1)
		}
		reverted, err := database.MigrateDown(ctx, pool, migDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "migrate down failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Reverted migration:", reverted)
	case "status":
		list, err := database.MigrationStatus(ctx, pool)
		if err != nil {
			fmt.Fprintf(os.Stderr, "status failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Applied migrations (%s):\n", strconv.Itoa(len(list)))
		for _, m := range list {
			fmt.Println("  -", m)
		}
	case "seed":
		if !cfg.IsDevOrTest() {
			fmt.Fprintln(os.Stderr, "refusing to run synthetic seed outside development/testing")
			os.Exit(1)
		}
		if err := database.Seed(ctx, pool, *count); err != nil {
			fmt.Fprintf(os.Stderr, "seed failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Seed completed successfully (extra synthetic items: %d).\n", *count)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		os.Exit(1)
	}
}

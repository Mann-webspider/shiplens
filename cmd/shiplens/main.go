// Command shiplens is the single binary. It is the only place that wires
// dependencies together, reads the wall clock, or touches the environment.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Mann-webspider/shiplens/internal/demo"
	"github.com/Mann-webspider/shiplens/internal/store/sqlite"
)

// systemClock is the real clock. Nothing outside this package may read the time;
// everything else takes a ports.Clock so its behaviour stays testable.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "shiplens: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: shiplens demo --seed [--db PATH]")
	}
	switch args[0] {
	case "demo":
		return runDemo(args[1:])
	default:
		return fmt.Errorf("unknown command %q; usage: shiplens demo --seed [--db PATH]", args[0])
	}
}

func defaultDBPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}
	return filepath.Join(home, ".shiplens", "shiplens.db"), nil
}

func runDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	seed := fs.Bool("seed", false, "write a synthetic organisation into the database")
	dbPath := fs.String("db", "", "database path (default ~/.shiplens/shiplens.db)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !*seed {
		return errors.New("demo needs --seed")
	}

	path := *dbPath
	if path == "" {
		var err error
		if path, err = defaultDBPath(); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	db, err := sqlite.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := sqlite.Up(db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	ctx := context.Background()
	repo := sqlite.NewRepository(db)
	events := demo.Events(systemClock{}.Now())
	for _, e := range events {
		if err := repo.SaveEvent(ctx, e); err != nil {
			return err
		}
	}

	stored, err := repo.Events(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("seeded %d events into %s (%d stored)\n", len(events), path, len(stored))
	return nil
}

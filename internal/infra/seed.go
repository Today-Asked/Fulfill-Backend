package infra

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
)

func RunSeed(ctx context.Context, db lib.Database) error {
	entries, err := os.ReadDir(filepath.Join("internal", "migration"))
	if err != nil {
		return lib.Wrap(err, "ReadDir")
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	driver := db.GetDriver(ctx)
	for _, name := range names {
		sqlBytes, err := os.ReadFile(filepath.Join("internal", "migration", name))
		if err != nil {
			return lib.Wrap(err, "ReadFile")
		}

		if _, err := driver.ExecContext(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}

	return nil
}

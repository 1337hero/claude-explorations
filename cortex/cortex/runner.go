package cortex

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func RunAll(ctx context.Context, d *veradb.DB, cfg *config.Config) error {
	steps := []struct {
		name string
		fn   func(context.Context, *veradb.DB, *config.Config) error
	}{
		{"consolidate", RunConsolidate},
		{"decay", RunDecay},
		{"prune", RunPrune},
		{"reindex", RunReindex},
		{"bulletin", RunBulletin},
	}

	var stepErrors []error

	for _, step := range steps {
		start := time.Now()
		log.Printf("cortex: starting %s", step.name)
		if err := step.fn(ctx, d, cfg); err != nil {
			log.Printf("cortex: %s failed (%v): %v", step.name, time.Since(start), err)
			stepErrors = append(stepErrors, fmt.Errorf("%s: %w", step.name, err))
		} else {
			log.Printf("cortex: %s completed (%v)", step.name, time.Since(start))
		}
	}
	if len(stepErrors) > 0 {
		return fmt.Errorf("maintenance run completed with %d failed step(s): %w", len(stepErrors), errors.Join(stepErrors...))
	}
	return nil
}

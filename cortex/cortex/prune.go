package cortex

import (
	"context"
	"log"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func RunPrune(_ context.Context, d *veradb.DB, cfg *config.Config) error {
	pc := cfg.Tasks.Prune
	report, err := d.PruneSuppressedMemories(pc.SuppressedDays)
	if err != nil {
		return err
	}
	log.Printf("cortex: prune candidates=%d deleted=%d skipped_active_edges=%d edge_rows_deleted=%d",
		report.Candidates, report.Deleted, report.SkippedActiveEdges, report.EdgeRowsDeleted)
	return nil
}

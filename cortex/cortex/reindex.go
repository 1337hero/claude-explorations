package cortex

import (
	"context"
	"log"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func RunReindex(_ context.Context, d *veradb.DB, _ *config.Config) error {
	report, err := d.ReindexMemoryCentrality()
	if err != nil {
		return err
	}
	log.Printf("cortex: reindex memories_indexed=%d max_degree=%d",
		report.MemoriesIndexed, report.MaxDegree)
	return nil
}

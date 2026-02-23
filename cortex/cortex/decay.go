package cortex

import (
	"context"
	"log"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func RunDecay(_ context.Context, d *veradb.DB, cfg *config.Config) error {
	dc := cfg.Tasks.Decay
	report, err := d.DecayMemories(dc.Factor, dc.ExemptTypes, dc.ImportanceFloor, dc.OlderThanDays, dc.EmotionIntensityFloor)
	if err != nil {
		return err
	}
	log.Printf("cortex: decay updated=%d", report.Updated)
	return nil
}

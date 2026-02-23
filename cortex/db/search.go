package db

import (
	"sort"
)

func (db *DB) SearchFTS(query string, topK int) ([]ScoredMemory, error) {
	results, err := db.searchFTS(query, topK)
	if err != nil {
		return nil, err
	}
	if err := db.touchScoredMemoryAccess(results); err != nil {
		return nil, err
	}
	return results, nil
}

func (db *DB) searchFTS(query string, topK int) ([]ScoredMemory, error) {
	rows, err := db.conn.Query(
		`SELECT m.id, m.type, m.content, m.title, m.importance, m.source, m.tags, m.created_at, m.updated_at, m.accessed_at, m.access_count, m.archived, m.suppressed_at, f.rank
		 FROM memories_fts f
		 INNER JOIN memories m ON m.id = f.memory_id
		 WHERE memories_fts MATCH ? AND m.suppressed_at IS NULL
		 ORDER BY f.rank ASC
		 LIMIT ?`,
		query, topK,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ScoredMemory
	for rows.Next() {
		var m Memory
		var rank float64
		if err := rows.Scan(
			&m.ID, &m.Type, &m.Content, &m.Title, &m.Importance, &m.Source, &m.Tags,
			&m.CreatedAt, &m.UpdatedAt, &m.AccessedAt, &m.AccessCount, &m.Archived, &m.SuppressedAt, &rank,
		); err != nil {
			return nil, err
		}
		results = append(results, ScoredMemory{
			Memory:   m,
			FTSScore: -rank,
		})
	}
	return results, rows.Err()
}

func (db *DB) SearchHybrid(query string, queryVec []float32, topK int) ([]ScoredMemory, error) {
	if topK <= 0 {
		return []ScoredMemory{}, nil
	}

	ftsResults, err := db.searchFTS(query, 80)
	if err != nil {
		return nil, err
	}
	if len(ftsResults) == 0 {
		ftsResults, err = db.searchSubstringFallback(query, 80)
		if err != nil {
			return nil, err
		}
	}

	vectorResults := []ScoredMemory{}
	if len(queryVec) > 0 {
		vectorResults, err = db.NearestNeighbors(queryVec, 80, nil)
		if err != nil {
			return nil, err
		}
	}

	resultMap := make(map[string]*ScoredMemory)
	hasFTS := make(map[string]bool)
	minFTS, maxFTS := 0.0, 0.0
	haveFTSRange := false

	for _, r := range ftsResults {
		sm := ScoredMemory{Memory: r.Memory, FTSScore: r.FTSScore}
		resultMap[r.Memory.ID] = &sm
		hasFTS[r.Memory.ID] = true
		if !haveFTSRange {
			minFTS = r.FTSScore
			maxFTS = r.FTSScore
			haveFTSRange = true
		} else {
			if r.FTSScore < minFTS {
				minFTS = r.FTSScore
			}
			if r.FTSScore > maxFTS {
				maxFTS = r.FTSScore
			}
		}
	}

	for _, r := range vectorResults {
		if existing, found := resultMap[r.Memory.ID]; found {
			existing.VectorScore = r.VectorScore
		} else {
			sm := ScoredMemory{Memory: r.Memory, VectorScore: r.VectorScore}
			resultMap[r.Memory.ID] = &sm
		}
	}

	var results []*ScoredMemory
	ftsWeight := 0.4
	vectorWeight := 0.6
	if len(ftsResults) > 0 && len(vectorResults) == 0 {
		ftsWeight = 1.0
		vectorWeight = 0.0
	} else if len(ftsResults) == 0 && len(vectorResults) > 0 {
		ftsWeight = 0.0
		vectorWeight = 1.0
	}

	for _, sm := range resultMap {
		normFTS := 0.0
		if hasFTS[sm.Memory.ID] && haveFTSRange {
			normFTS = normalizeScore(sm.FTSScore, minFTS, maxFTS)
		}
		sm.FusedScore = (ftsWeight * normFTS) + (vectorWeight * sm.VectorScore)

		results = append(results, sm)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].FusedScore > results[j].FusedScore
	})

	if len(results) > topK {
		results = results[:topK]
	}

	finalResults := make([]ScoredMemory, len(results))
	for i, sm := range results {
		finalResults[i] = *sm
	}

	if err := db.touchScoredMemoryAccess(finalResults); err != nil {
		return nil, err
	}

	return finalResults, nil
}

func (db *DB) searchSubstringFallback(query string, topK int) ([]ScoredMemory, error) {
	pattern := "%" + query + "%"
	memories, err := db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at
		 FROM memories
		 WHERE suppressed_at IS NULL AND (title LIKE ? OR content LIKE ?)
		 ORDER BY importance DESC
		 LIMIT ?`,
		pattern, pattern, topK,
	)
	if err != nil {
		return nil, err
	}

	out := make([]ScoredMemory, 0, len(memories))
	for i, m := range memories {
		out = append(out, ScoredMemory{
			Memory:   m,
			FTSScore: 1.0 / float64(i+1),
		})
	}
	return out, nil
}

func (db *DB) touchScoredMemoryAccess(results []ScoredMemory) error {
	ids := make([]string, 0, len(results))
	for _, r := range results {
		ids = append(ids, r.Memory.ID)
	}
	return db.touchMemoryIDs(ids)
}

func normalizeScore(score, min, max float64) float64 {
	if max == min {
		return 0.5
	}
	normalized := (score - min) / (max - min)
	if normalized < 0 {
		normalized = 0
	} else if normalized > 1 {
		normalized = 1
	}
	return normalized
}

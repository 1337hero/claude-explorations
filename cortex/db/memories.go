package db

import "database/sql"

type Memory struct {
	ID           string
	Type         string
	Content      string
	Title        string
	Importance   float64
	Source       string
	Tags         string
	CreatedAt    string
	UpdatedAt    string
	AccessedAt   string
	AccessCount  int
	Archived     int
	SuppressedAt sql.NullString
	Emotion      string
	Intensity    int
}

func (db *DB) InsertMemory(m Memory) error {
	if m.ID == "" {
		m.ID = newID()
	}
	ts := now()
	if m.CreatedAt == "" {
		m.CreatedAt = ts
	}
	if m.UpdatedAt == "" {
		m.UpdatedAt = ts
	}

	_, err := db.conn.Exec(
		`INSERT INTO memories (id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.Type, m.Content, m.Title, m.Importance, m.Source, m.Tags,
		m.CreatedAt, m.UpdatedAt, m.AccessedAt, m.AccessCount, m.Archived, m.SuppressedAt,
		m.Emotion, m.Intensity,
	)
	return err
}

func (db *DB) GetMemory(id string) (*Memory, error) {
	row := db.conn.QueryRow(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE id = ?`, id,
	)
	var m Memory
	err := row.Scan(
		&m.ID, &m.Type, &m.Content, &m.Title, &m.Importance, &m.Source, &m.Tags,
		&m.CreatedAt, &m.UpdatedAt, &m.AccessedAt, &m.AccessCount, &m.Archived, &m.SuppressedAt,
		&m.Emotion, &m.Intensity,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (db *DB) GetMemoryByTitle(title string) (*Memory, error) {
	row := db.conn.QueryRow(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE title = ? AND suppressed_at IS NULL LIMIT 1`, title,
	)
	var m Memory
	err := row.Scan(
		&m.ID, &m.Type, &m.Content, &m.Title, &m.Importance, &m.Source, &m.Tags,
		&m.CreatedAt, &m.UpdatedAt, &m.AccessedAt, &m.AccessCount, &m.Archived, &m.SuppressedAt,
		&m.Emotion, &m.Intensity,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (db *DB) ListByType(memType string, limit int) ([]Memory, error) {
	memories, err := db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE type = ? AND suppressed_at IS NULL ORDER BY importance DESC LIMIT ?`, memType, limit,
	)
	if err != nil {
		return nil, err
	}
	if err := db.touchMemoriesAccess(memories); err != nil {
		return nil, err
	}
	return memories, nil
}

func (db *DB) ListByImportance(limit int) ([]Memory, error) {
	memories, err := db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE suppressed_at IS NULL ORDER BY importance DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	if err := db.touchMemoriesAccess(memories); err != nil {
		return nil, err
	}
	return memories, nil
}

func (db *DB) ListRecentMemories(limit int) ([]Memory, error) {
	memories, err := db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE suppressed_at IS NULL ORDER BY created_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	if err := db.touchMemoriesAccess(memories); err != nil {
		return nil, err
	}
	return memories, nil
}

func (db *DB) SearchMemories(query string, limit int) ([]Memory, error) {
	pattern := "%" + query + "%"
	memories, err := db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE suppressed_at IS NULL AND (title LIKE ? OR content LIKE ?) ORDER BY importance DESC LIMIT ?`,
		pattern, pattern, limit,
	)
	if err != nil {
		return nil, err
	}
	if err := db.touchMemoriesAccess(memories); err != nil {
		return nil, err
	}
	return memories, nil
}

func (db *DB) SuppressMemory(id string) error {
	result, err := db.conn.Exec(
		`UPDATE memories SET suppressed_at = ? WHERE id = ?`, now(), id,
	)
	if err != nil {
		return err
	}
	return requireRowsAffected(result)
}

func (db *DB) UnsuppressMemory(id string) error {
	result, err := db.conn.Exec(
		`UPDATE memories SET suppressed_at = NULL WHERE id = ?`, id,
	)
	if err != nil {
		return err
	}
	return requireRowsAffected(result)
}

func (db *DB) CountByType() (map[string]int, error) {
	rows, err := db.conn.Query(`SELECT type, COUNT(*) FROM memories WHERE suppressed_at IS NULL GROUP BY type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var t string
		var c int
		if err := rows.Scan(&t, &c); err != nil {
			return nil, err
		}
		counts[t] = c
	}
	return counts, rows.Err()
}

func (db *DB) ListAllActive() ([]Memory, error) {
	return db.queryMemories(
		`SELECT id, type, content, title, importance, source, tags, created_at, updated_at, accessed_at, access_count, archived, suppressed_at, emotion, intensity
		 FROM memories WHERE suppressed_at IS NULL ORDER BY created_at ASC`,
	)
}

func (db *DB) queryMemories(query string, args ...any) ([]Memory, error) {
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(
			&m.ID, &m.Type, &m.Content, &m.Title, &m.Importance, &m.Source, &m.Tags,
			&m.CreatedAt, &m.UpdatedAt, &m.AccessedAt, &m.AccessCount, &m.Archived, &m.SuppressedAt,
			&m.Emotion, &m.Intensity,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (db *DB) touchMemoriesAccess(memories []Memory) error {
	ids := make([]string, 0, len(memories))
	for _, m := range memories {
		ids = append(ids, m.ID)
	}
	return db.touchMemoryIDs(ids)
}

func (db *DB) touchMemoryIDs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(ids))
	uniq := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return nil
	}

	ts := now()
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`UPDATE memories
		 SET accessed_at = ?, access_count = COALESCE(access_count, 0) + 1
		 WHERE id = ? AND suppressed_at IS NULL`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, id := range uniq {
		if _, err := stmt.Exec(ts, id); err != nil {
			return err
		}
	}

	return tx.Commit()
}

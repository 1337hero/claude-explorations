package db

type Session struct {
	ID        string
	Date      string
	Summary   string
	Emotion   string
	Intensity int
	CreatedAt string
}

func (db *DB) InsertSession(s Session) error {
	if s.ID == "" {
		s.ID = newID()
	}
	if s.CreatedAt == "" {
		s.CreatedAt = now()
	}
	if s.Date == "" {
		s.Date = today()
	}

	_, err := db.conn.Exec(
		`INSERT INTO sessions (id, date, summary, emotion, intensity, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		s.ID, s.Date, s.Summary, s.Emotion, s.Intensity, s.CreatedAt,
	)
	return err
}

func (db *DB) ListRecentSessions(limit int) ([]Session, error) {
	rows, err := db.conn.Query(
		`SELECT id, date, summary, emotion, intensity, created_at FROM sessions ORDER BY date DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.Date, &s.Summary, &s.Emotion, &s.Intensity, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

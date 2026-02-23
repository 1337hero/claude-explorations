package db

import (
	"encoding/binary"
	"fmt"
	"math"
)

type ScoredMemory struct {
	Memory      Memory
	FTSScore    float64
	VectorScore float64
	FusedScore  float64
}

type neighbor struct {
	memoryID string
	score    float64
}

func (db *DB) UpsertEmbedding(memoryID, model string, vec []float32) error {
	data := encodeVector(vec)
	_, err := db.conn.Exec(
		`INSERT INTO memory_embeddings (memory_id, embedding, model, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(memory_id) DO UPDATE SET embedding = excluded.embedding, model = excluded.model, updated_at = excluded.updated_at`,
		memoryID, data, model, now(),
	)
	return err
}

func (db *DB) GetEmbedding(memoryID string) ([]float32, error) {
	var data []byte
	err := db.conn.QueryRow(
		`SELECT embedding FROM memory_embeddings WHERE memory_id = ?`,
		memoryID,
	).Scan(&data)
	if err != nil {
		return nil, err
	}
	return decodeVector(data)
}

func (db *DB) ListEmbeddings() (map[string][]float32, error) {
	rows, err := db.conn.Query(
		`SELECT e.memory_id, e.embedding
		 FROM memory_embeddings e
		 INNER JOIN memories m ON m.id = e.memory_id
		 WHERE m.suppressed_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]float32)
	for rows.Next() {
		var memoryID string
		var data []byte
		if err := rows.Scan(&memoryID, &data); err != nil {
			return nil, err
		}
		vec, err := decodeVector(data)
		if err != nil {
			return nil, err
		}
		result[memoryID] = vec
	}
	return result, rows.Err()
}

func (db *DB) ListEmbeddingModels() (map[string]string, error) {
	rows, err := db.conn.Query(
		`SELECT e.memory_id, e.model
		 FROM memory_embeddings e
		 INNER JOIN memories m ON m.id = e.memory_id
		 WHERE m.suppressed_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var memoryID, model string
		if err := rows.Scan(&memoryID, &model); err != nil {
			return nil, err
		}
		result[memoryID] = model
	}
	return result, rows.Err()
}

func (db *DB) NearestNeighbors(target []float32, topK int, excludeIDs []string) ([]ScoredMemory, error) {
	if topK <= 0 {
		return []ScoredMemory{}, nil
	}

	embeddings, err := db.ListEmbeddings()
	if err != nil {
		return nil, err
	}

	excludeMap := make(map[string]bool)
	for _, id := range excludeIDs {
		excludeMap[id] = true
	}

	var neighbors []neighbor

	targetNorm := vectorNorm(target)
	if targetNorm == 0 {
		targetNorm = 1
	}

	for memoryID, vec := range embeddings {
		if excludeMap[memoryID] {
			continue
		}
		sim := cosineSimilarity(target, vec, targetNorm)
		neighbors = append(neighbors, neighbor{memoryID: memoryID, score: sim})
	}

	sortByScore(neighbors)

	if len(neighbors) > topK {
		neighbors = neighbors[:topK]
	}

	result := make([]ScoredMemory, 0, len(neighbors))
	for _, n := range neighbors {
		mem, err := db.GetMemory(n.memoryID)
		if err != nil {
			return nil, err
		}
		if mem == nil || mem.SuppressedAt.Valid {
			continue
		}
		result = append(result, ScoredMemory{
			Memory:      *mem,
			VectorScore: n.score,
		})
	}

	return result, nil
}

func encodeVector(vec []float32) []byte {
	data := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(v))
	}
	return data
}

func decodeVector(data []byte) ([]float32, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid vector data length: %d", len(data))
	}
	count := len(data) / 4
	vec := make([]float32, count)
	for i := 0; i < count; i++ {
		bits := binary.LittleEndian.Uint32(data[i*4 : i*4+4])
		vec[i] = math.Float32frombits(bits)
	}
	return vec, nil
}

func cosineSimilarity(a, b []float32, normA float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	dot := 0.0
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	normB := vectorNorm(b)
	if normB == 0 {
		normB = 1
	}
	denom := normA * normB
	if denom == 0 {
		return 0
	}
	return dot / denom
}

func vectorNorm(vec []float32) float64 {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum)
}

func sortByScore(neighbors []neighbor) {
	for i := 0; i < len(neighbors); i++ {
		maxIdx := i
		for j := i + 1; j < len(neighbors); j++ {
			if neighbors[j].score > neighbors[maxIdx].score {
				maxIdx = j
			}
		}
		neighbors[i], neighbors[maxIdx] = neighbors[maxIdx], neighbors[i]
	}
}

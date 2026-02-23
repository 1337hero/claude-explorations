package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DBPath          string          `yaml:"db_path"`
	BulletinOutput  string          `yaml:"bulletin_output"`
	Bulletin        BulletinConfig  `yaml:"bulletin"`
	Tasks           TasksConfig     `yaml:"tasks"`
	Embedding       EmbeddingConfig `yaml:"embedding"`
}

type BulletinConfig struct {
	Model    string `yaml:"model"`
	MaxWords int    `yaml:"max_words"`
}

type TasksConfig struct {
	Decay         DecayConfig         `yaml:"decay"`
	Prune         PruneConfig         `yaml:"prune"`
	Consolidation ConsolidationConfig `yaml:"consolidation"`
	Reindex       ReindexConfig       `yaml:"reindex"`
}

type DecayConfig struct {
	Factor                float64  `yaml:"factor"`
	ExemptTypes           []string `yaml:"exempt_types"`
	ImportanceFloor       float64  `yaml:"importance_floor"`
	OlderThanDays         int      `yaml:"older_than_days"`
	EmotionIntensityFloor int      `yaml:"emotion_intensity_floor"`
}

type PruneConfig struct {
	SuppressedDays int `yaml:"suppressed_days"`
}

type ConsolidationConfig struct{}
type ReindexConfig struct{}

type EmbeddingConfig struct {
	Provider          string  `yaml:"provider"`
	BaseURL           string  `yaml:"base_url"`
	Model             string  `yaml:"model"`
	Dimensions        int     `yaml:"dimensions"`
	SimilarityThreshold float64 `yaml:"similarity_threshold"`
	MergeThreshold    float64 `yaml:"merge_threshold"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.DBPath == "" {
		cfg.DBPath = "../brain.db"
	}
	if cfg.BulletinOutput == "" {
		cfg.BulletinOutput = "../MEMORY.md"
	}
	if cfg.Bulletin.Model == "" {
		cfg.Bulletin.Model = "claude-haiku-4-5-20251001"
	}
	if cfg.Bulletin.MaxWords == 0 {
		cfg.Bulletin.MaxWords = 500
	}
	if cfg.Tasks.Decay.Factor == 0 {
		cfg.Tasks.Decay.Factor = 0.95
	}
	if len(cfg.Tasks.Decay.ExemptTypes) == 0 {
		cfg.Tasks.Decay.ExemptTypes = []string{"identity", "relationship", "thread"}
	}
	if cfg.Tasks.Decay.ImportanceFloor == 0 {
		cfg.Tasks.Decay.ImportanceFloor = 0.1
	}
	if cfg.Tasks.Decay.OlderThanDays == 0 {
		cfg.Tasks.Decay.OlderThanDays = 30
	}
	if cfg.Tasks.Decay.EmotionIntensityFloor == 0 {
		cfg.Tasks.Decay.EmotionIntensityFloor = 4
	}
	if cfg.Tasks.Prune.SuppressedDays == 0 {
		cfg.Tasks.Prune.SuppressedDays = 30
	}
	if cfg.Embedding.Provider == "" {
		cfg.Embedding.Provider = "ollama"
	}
	if cfg.Embedding.BaseURL == "" {
		cfg.Embedding.BaseURL = "http://127.0.0.1:11434"
	}
	if cfg.Embedding.Model == "" {
		cfg.Embedding.Model = "all-minilm"
	}
	if cfg.Embedding.Dimensions == 0 {
		cfg.Embedding.Dimensions = 384
	}
	if cfg.Embedding.SimilarityThreshold == 0 {
		cfg.Embedding.SimilarityThreshold = 0.85
	}
	if cfg.Embedding.MergeThreshold == 0 {
		cfg.Embedding.MergeThreshold = 0.95
	}
}

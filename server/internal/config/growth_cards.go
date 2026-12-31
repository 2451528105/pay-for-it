package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// 成长卡价格
type GrowthCardCost struct {
	Health    int `json:"HEALTH"`
	Mind      int `json:"MIND"`
	Skill     int `json:"SKILL"`
	Cognition int `json:"COGNITION"`
	Social    int `json:"SOCIAL"`
}

// 成长卡数据
type GrowthCard struct {
	Code      string         `json:"code"`
	Title     string         `json:"title"`
	ValueKind int            `json:"value_kind"`
	Point     int            `json:"point"`
	Level     string         `json:"level"`
	Cost      GrowthCardCost `json:"cost"`
}

type CardCatalog struct {
	Low    []*GrowthCard
	Medium []*GrowthCard
	High   []*GrowthCard
}

var Cards = &CardCatalog{}

func (c *CardCatalog) Init(dir string) error {
	low, err := loadCardFile(filepath.Join(dir, "growth_cards_low.json"))
	if err != nil {
		return err
	}
	medium, err := loadCardFile(filepath.Join(dir, "growth_cards_medium.json"))
	if err != nil {
		return err
	}
	high, err := loadCardFile(filepath.Join(dir, "growth_cards_high.json"))
	if err != nil {
		return err
	}
	c.Low, c.Medium, c.High = low, medium, high
	return nil
}

func loadCardFile(path string) ([]*GrowthCard, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cards := make([]*GrowthCard, 0)
	if err = json.Unmarshal(raw, &cards); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return cards, nil
}

func (c *CardCatalog) Get(level, code string) *GrowthCard {
	var pool []*GrowthCard
	switch level {
	case "LOW":
		pool = c.Low
	case "MEDIUM":
		pool = c.Medium
	case "HIGH":
		pool = c.High
	default:
		return nil
	}
	for _, card := range pool {
		if card != nil && card.Code == code {
			return card
		}
	}
	return nil
}

func (c *CardCatalog) Codes(level string) []string {
	var pool []*GrowthCard
	switch level {
	case "LOW":
		pool = c.Low
	case "MEDIUM":
		pool = c.Medium
	case "HIGH":
		pool = c.High
	}
	codes := make([]string, 0, len(pool))
	for _, card := range pool {
		if card == nil {
			continue
		}
		codes = append(codes, card.Code)
	}
	return codes
}

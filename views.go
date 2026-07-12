package main

import (
	"html/template"
)

type AttackView struct {
	Modifier   string `json:"modifier"`
	Name       string `json:"name"`
	Range      string `json:"range"`
	Damage     string `json:"damage"`
	DamageType string `json:"damageType"`
}

type FeatureView struct {
	Title       string        `json:"title"`
	Type        string        `json:"type"`
	Description template.HTML `json:"description"`
}

type AdversaryView struct {
	ID             int32  `json:"id"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	Tier           int32  `json:"tier"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	Motives        string `json:"motives"`
	Experiences    string `json:"experiences"`
	Difficulty     string `json:"difficulty"`
	ThresholdMinor string `json:"thresholdMinor"`
	ThresholdMajor string `json:"thresholdMajor"`
	Hp             string `json:"hp"`
	Stress         string `json:"stress"`
	Attack         AttackView
	Features       []FeatureView
}

type EncounterAdversary struct {
	Count  int    `json:"count"`
	Source string `json:"source"`
	AdversaryView
}

type EncounterView struct {
	ID          int32
	Name        string
	Adversaries []EncounterAdversary
	TotalCount  int
}

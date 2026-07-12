package main

import (
	"encoding/json"
	"fmt"

	"github.com/mhetem/DHEncounters/internal/database"
)

func toAdversaryView(a database.Adversary) (AdversaryView, error) {
	v := AdversaryView{
		ID:             a.ID,
		Slug:           a.Slug,
		Name:           a.Name,
		Tier:           a.Tier,
		Type:           a.Type,
		Description:    a.Description,
		Motives:        a.Motives,
		Experiences:    a.Experiences,
		Difficulty:     a.Difficulty,
		ThresholdMinor: a.ThresholdMinor,
		ThresholdMajor: a.ThresholdMajor,
		Hp:             a.Hp,
		Stress:         a.Stress,
	}

	if len(a.StandardAttack) > 0 {
		if err := json.Unmarshal(a.StandardAttack, &v.Attack); err != nil {
			return v, fmt.Errorf("decode attack for %s: %w", a.Slug, err)
		}
	}
	if len(a.Features) > 0 {
		if err := json.Unmarshal(a.Features, &v.Features); err != nil {
			return v, fmt.Errorf("decode features for %s: %w", a.Slug, err)
		}
	}
	return v, nil
}

func toEncounterView(e database.Encounter) (EncounterView, error) {
	v := EncounterView{ID: e.ID, Name: e.EncounterName}
	if len(e.Adversaries) > 0 {
		if err := json.Unmarshal(e.Adversaries, &v.Adversaries); err != nil {
			return v, fmt.Errorf("decode encounter %d: %w", e.ID, err)
		}
	}
	for _, a := range v.Adversaries {
		v.TotalCount += a.Count
	}
	return v, nil
}

func toCustomAdversaryView(a database.CustomAdversary) (AdversaryView, error) {
	v := AdversaryView{
		ID:             a.ID,
		Slug:           a.Slug,
		Name:           a.Name,
		Tier:           a.Tier,
		Type:           a.Type,
		Description:    a.Description,
		Motives:        a.Motives,
		Experiences:    a.Experiences,
		Difficulty:     a.Difficulty,
		ThresholdMinor: a.ThresholdMinor,
		ThresholdMajor: a.ThresholdMajor,
		Hp:             a.Hp,
		Stress:         a.Stress,
	}

	if len(a.StandardAttack) > 0 {
		if err := json.Unmarshal(a.StandardAttack, &v.Attack); err != nil {
			return v, fmt.Errorf("decode attack for %s: %w", a.Slug, err)
		}
	}
	if len(a.Features) > 0 {
		if err := json.Unmarshal(a.Features, &v.Features); err != nil {
			return v, fmt.Errorf("decode features for %s: %w", a.Slug, err)
		}
	}
	return v, nil
}

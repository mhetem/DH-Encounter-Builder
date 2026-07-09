package main

type Adversary struct {
	Name           string `json:"name"`
	Tier           string `json:"tier"`
	Type           string `json:"type"`
	HordeNumber    string `json:"hordeNumber"`
	Description    string `json:"description"`
	Motives        string `json:"motives"`
	Experiences    string `json:"experiences"`
	Difficulty     string `json:"difficulty"`
	ThresholdMinor string `json:"thresholdMinor"`
	ThresholdMajor string `json:"thresholdMajor"`
	Hp             string `json:"hp"`
	Stress         string `json:"stress"`
	StandardAttack struct {
		Modifier   string `json:"modifier"`
		Name       string `json:"name"`
		Range      string `json:"range"`
		Damage     string `json:"damage"`
		DamageType string `json:"damageType"`
	} `json:"standardAttack"`
	Features []struct {
		Title       string `json:"title"`
		Type        string `json:"type"`
		Description string `json:"description"`
	} `json:"features"`
}

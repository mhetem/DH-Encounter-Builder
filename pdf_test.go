package main

import "testing"

func TestEncounterPDF(t *testing.T) {
	feat := []FeatureView{
		{Title: "Relentless (3)", Type: "Passive", Description: "Spend <strong>Fear</strong> to spotlight. What&#39;s yours is <em>mine</em>."},
		{Title: "Earth Eruption", Type: "Action", Description: "Mark a Stress. AT&T & co. 2d4+7 damage."},
	}
	full := AdversaryView{
		Name: "Acid Burrower", Tier: 1, Type: "Solo",
		Description: "A horse-sized insect.", Motives: "Burrow & feed",
		Experiences: "Tremor Sense +2", Difficulty: "14",
		ThresholdMinor: "8", ThresholdMajor: "15", Hp: "8", Stress: "3",
		Attack:   AttackView{Modifier: "+3", Name: "Claws", Range: "Very Close", Damage: "1d12+2", DamageType: "phy"},
		Features: feat,
	}
	enc := EncounterView{
		ID: 1, Name: "Test Encounter",
		Adversaries: []EncounterAdversary{
			{Count: 1, Source: "official", AdversaryView: full},
			{Count: 3, Source: "official", AdversaryView: full},
			// Empty fields -> em dashes via dash()/thresholds().
			{Count: 1, Source: "custom", AdversaryView: AdversaryView{Name: "Blank", Tier: 0, Type: "Minion"}},
		},
	}

	out, err := encounterPDF([]EncounterView{enc})
	if err != nil {
		t.Fatalf("encounterPDF: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("encounterPDF returned no bytes")
	}
}

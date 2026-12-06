package service

import (
	"testing"

	"med_analyses/services/analytics-service/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestMLSimulator_AllNormal(t *testing.T) {
	ml := NewMLSimulator()
	indicators := map[string]float64{
		"HGB": 140, "RBC": 4.5, "HCT": 45, "MCV": 90,
		"PLT": 250, "WBC": 6, "NEUT": 60, "LYMPH": 30,
	}
	refs := map[string]*models.ReferenceValue{
		"HGB":   {MinValue: 130, MaxValue: 170, Unit: "г/л"},
		"RBC":   {MinValue: 4, MaxValue: 5.5, Unit: "10¹²/л"},
		"HCT":   {MinValue: 40, MaxValue: 50, Unit: "%"},
		"MCV":   {MinValue: 80, MaxValue: 100, Unit: "фл"},
		"PLT":   {MinValue: 150, MaxValue: 400, Unit: "10⁹/л"},
		"WBC":   {MinValue: 4, MaxValue: 9, Unit: "10⁹/л"},
		"NEUT":  {MinValue: 45, MaxValue: 75, Unit: "%"},
		"LYMPH": {MinValue: 20, MaxValue: 45, Unit: "%"},
	}
	status, summary := ml.Analyze("MALE", indicators, refs)
	assert.Equal(t, "NORMAL", status)
	assert.Contains(t, summary, "Норма")
}

func TestMLSimulator_Pathology(t *testing.T) {
	ml := NewMLSimulator()
	indicators := map[string]float64{
		"HGB": 100, "RBC": 4.5, "HCT": 45, "MCV": 90, // HGB low
		"PLT": 250, "WBC": 6, "NEUT": 60, "LYMPH": 30,
	}
	refs := map[string]*models.ReferenceValue{
		"HGB":   {MinValue: 130, MaxValue: 170, Unit: "г/л"},
		"RBC":   {MinValue: 4, MaxValue: 5.5, Unit: "10¹²/л"},
		"HCT":   {MinValue: 40, MaxValue: 50, Unit: "%"},
		"MCV":   {MinValue: 80, MaxValue: 100, Unit: "фл"},
		"PLT":   {MinValue: 150, MaxValue: 400, Unit: "10⁹/л"},
		"WBC":   {MinValue: 4, MaxValue: 9, Unit: "10⁹/л"},
		"NEUT":  {MinValue: 45, MaxValue: 75, Unit: "%"},
		"LYMPH": {MinValue: 20, MaxValue: 45, Unit: "%"},
	}
	status, summary := ml.Analyze("MALE", indicators, refs)
	assert.Equal(t, "PATHOLOGY", status)
	assert.Contains(t, summary, "Патология")
	assert.Contains(t, summary, "Гемоглобин")
}

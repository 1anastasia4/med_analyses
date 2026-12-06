package service

import (
	"fmt"
	"strings"

	"med_analyses/services/analytics-service/internal/models"
)

type MLSimulator struct{}

func NewMLSimulator() *MLSimulator {
	return &MLSimulator{}
}

func (m *MLSimulator) Analyze(gender string, indicators map[string]float64, references map[string]*models.ReferenceValue) (string, string) {
	var deviations []string
	allNormal := true

	codes := []string{"HGB", "RBC", "HCT", "MCV", "PLT", "WBC", "NEUT", "LYMPH"}
	names := map[string]string{
		"HGB":   "Гемоглобин",
		"RBC":   "Эритроциты",
		"HCT":   "Гематокрит",
		"MCV":   "Средний объём эритроцита",
		"PLT":   "Тромбоциты",
		"WBC":   "Лейкоциты",
		"NEUT":  "Нейтрофилы",
		"LYMPH": "Лимфоциты",
	}

	for _, code := range codes {
		value, ok := indicators[code]
		if !ok {
			allNormal = false
			deviations = append(deviations, fmt.Sprintf("%s: отсутствует", names[code]))
			continue
		}
		ref, ok := references[code]
		if !ok {
			allNormal = false
			deviations = append(deviations, fmt.Sprintf("%s: нет референса", names[code]))
			continue
		}
		if value < ref.MinValue || value > ref.MaxValue {
			allNormal = false
			deviations = append(deviations, fmt.Sprintf("%s: %.2f %s (норма %.2f-%.2f)", names[code], value, ref.Unit, ref.MinValue, ref.MaxValue))
		}
	}

	if allNormal {
		return "NORMAL", "Все показатели в пределах референсных значений. Результат: Норма."
	}

	summary := "Обнаружены отклонения: " + strings.Join(deviations, "; ") + ". Результат: Патология."
	return "PATHOLOGY", summary
}

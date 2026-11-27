package nutrition

import (
	"github.com/root1/calories-tracker/internal/domain"
)

type rdaBound struct {
	Default float64
	Min     float64
	Max     float64
}

func DefaultMicroTargets(profile domain.UserProfile) domain.MicroTargets {
	bounds := rdaBounds(profile)
	out := domain.EmptyMicroTargets()
	for _, meta := range domain.NutrientCatalog {
		bound := bounds[meta.Key]
		out[meta.Key] = domain.MicroTarget{
			Value: round1(bound.Default),
			Unit:  meta.Unit,
		}
	}
	return out
}

func ClampMicroTargets(profile domain.UserProfile, raw domain.MicroTargets) domain.MicroTargets {
	bounds := rdaBounds(profile)
	out := DefaultMicroTargets(profile)
	for _, meta := range domain.NutrientCatalog {
		bound := bounds[meta.Key]
		value := bound.Default
		if raw != nil {
			if custom, ok := raw[meta.Key]; ok && custom.Value > 0 {
				value = custom.Value
			}
		}
		if value < bound.Min {
			value = bound.Min
		}
		if value > bound.Max {
			value = bound.Max
		}
		out[meta.Key] = domain.MicroTarget{Value: round1(value), Unit: meta.Unit}
	}
	return out
}

func rdaBounds(profile domain.UserProfile) map[string]rdaBound {
	female := profile.Sex == domain.SexFemale
	iron := 8.0
	if female {
		iron = 18
	}
	magnesium := 400.0
	if female {
		magnesium = 310
	}
	zinc := 11.0
	if female {
		zinc = 8
	}
	potassium := 3400.0
	if female {
		potassium = 2600
	}
	omega3 := 1600.0
	if female {
		omega3 = 1100
	}
	fiber := 38.0
	if female {
		fiber = 25
	}
	vitaminA := 900.0
	if female {
		vitaminA = 700
	}
	vitaminC := 90.0
	if female {
		vitaminC = 75
	}
	vitaminK := 120.0
	if female {
		vitaminK = 90
	}

	return map[string]rdaBound{
		"vitamin_a":  {Default: vitaminA, Min: 400, Max: 3000},
		"vitamin_c":  {Default: vitaminC, Min: 40, Max: 2000},
		"vitamin_d":  {Default: 15, Min: 10, Max: 100},
		"vitamin_e":  {Default: 15, Min: 7, Max: 1000},
		"vitamin_k":  {Default: vitaminK, Min: 55, Max: 1000},
		"vitamin_b1": {Default: 1.2, Min: 0.8, Max: 5},
		"vitamin_b2": {Default: 1.3, Min: 0.9, Max: 10},
		"vitamin_b3": {Default: 16, Min: 12, Max: 35},
		"vitamin_b6": {Default: 1.3, Min: 1, Max: 25},
		"vitamin_b9": {Default: 400, Min: 200, Max: 1000},
		"vitamin_b12": {Default: 2.4, Min: 2, Max: 100},
		"iron":       {Default: iron, Min: 8, Max: 45},
		"calcium":    {Default: 1000, Min: 800, Max: 2500},
		"magnesium":  {Default: magnesium, Min: 250, Max: 500},
		"zinc":       {Default: zinc, Min: 8, Max: 40},
		"potassium":  {Default: potassium, Min: 2000, Max: 4700},
		"sodium":     {Default: 1500, Min: 500, Max: 2300},
		"selenium":   {Default: 55, Min: 40, Max: 400},
		"iodine":     {Default: 150, Min: 90, Max: 1100},
		"copper":     {Default: 0.9, Min: 0.7, Max: 10},
		"omega3":     {Default: omega3, Min: 250, Max: 3000},
		"fiber":      {Default: fiber, Min: 20, Max: 50},
	}
}

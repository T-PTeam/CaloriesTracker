package nutrition

import (
	"math"
	"testing"

	"github.com/root1/calories-tracker/internal/domain"
)

func TestCalculateDailyTargets(t *testing.T) {
	weight := 80.0
	height := 180.0
	age := 30

	targets, err := CalculateDailyTargets(domain.UserProfile{
		WeightKg:      &weight,
		HeightCm:      &height,
		Age:           &age,
		Sex:           domain.SexMale,
		ActivityLevel: domain.ActivityModerate,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if targets.BMR < 1700 || targets.BMR > 1850 {
		t.Fatalf("unexpected bmr: %v", targets.BMR)
	}
	if targets.Calories < targets.BMR {
		t.Fatalf("tdee should exceed bmr: calories=%v bmr=%v", targets.Calories, targets.BMR)
	}
	if targets.Protein < 140 || targets.Protein > 150 {
		t.Fatalf("unexpected protein: %v", targets.Protein)
	}
	if targets.Fat <= 0 || targets.Carbs <= 0 {
		t.Fatalf("fat and carbs should be positive: fat=%v carbs=%v", targets.Fat, targets.Carbs)
	}
	if targets.Calories != targets.TDEE {
		t.Fatalf("maintain calories should equal tdee: calories=%v tdee=%v", targets.Calories, targets.TDEE)
	}
}

func TestCalculateDailyTargetsCut(t *testing.T) {
	weight := 80.0
	height := 180.0
	age := 30
	profile := domain.UserProfile{
		WeightKg:      &weight,
		HeightCm:      &height,
		Age:           &age,
		Sex:           domain.SexMale,
		ActivityLevel: domain.ActivityModerate,
		Goal:          domain.GoalCut,
	}
	targets, err := CalculateDailyTargets(profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := math.Round(targets.TDEE*0.85*10) / 10
	if math.Abs(targets.Calories-want) > 0.2 {
		t.Fatalf("cut calories want %v got %v (tdee %v)", want, targets.Calories, targets.TDEE)
	}
}

func TestDefaultAndClampMicroTargets(t *testing.T) {
	weight := 80.0
	height := 180.0
	age := 30
	profile := domain.UserProfile{
		WeightKg:      &weight,
		HeightCm:      &height,
		Age:           &age,
		Sex:           domain.SexMale,
		ActivityLevel: domain.ActivityModerate,
		Goal:          domain.GoalCut,
	}
	defaults := DefaultMicroTargets(profile)
	if defaults["vitamin_c"].Unit != "mg" {
		t.Fatalf("expected mg for vitamin c, got %s", defaults["vitamin_c"].Unit)
	}
	clamped := ClampMicroTargets(profile, domain.MicroTargets{
		"vitamin_c": {Value: 9000, Unit: "mg"},
		"iron":      {Value: 1, Unit: "mg"},
	})
	if clamped["vitamin_c"].Value > 2000 {
		t.Fatalf("vitamin c should be clamped, got %v", clamped["vitamin_c"].Value)
	}
	if clamped["iron"].Value < 8 {
		t.Fatalf("iron should be raised to floor, got %v", clamped["iron"].Value)
	}
}

func TestCalculateDailyTargetsRequiresFields(t *testing.T) {
	_, err := CalculateDailyTargets(domain.UserProfile{})
	if err == nil {
		t.Fatal("expected error for empty profile")
	}
}

package parser

import (
	"testing"
)

func TestDecodeAndValidate_ValidUkrainianMeal(t *testing.T) {
	content := `{
  "total_calories": 650,
  "total_protein": 45,
  "total_fat": 22,
  "total_carbs": 55,
  "eaten_at": "2026-08-05",
  "items": [
    {"name": "Вівсянка з молоком", "weight_g": 350, "calories": 325, "protein": 12, "fat": 8, "carbs": 50, "category": "long_acting_carbs"},
    {"name": "Яєчня з 2 яєць", "weight_g": 120, "calories": 180, "protein": 14, "fat": 13, "carbs": 1, "category": "high_quality_protein"},
    {"name": "Банан", "weight_g": 120, "calories": 145, "protein": 1.5, "fat": 0.5, "carbs": 4, "category": "fast_acting_carbs"}
  ]
}`

	meal, err := DecodeAndValidate(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(meal.Items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(meal.Items))
	}
	if meal.Items[0].Name != "Вівсянка з молоком" {
		t.Fatalf("unexpected first item name: %s", meal.Items[0].Name)
	}
	if meal.Items[0].Category != "long_acting_carbs" {
		t.Fatalf("unexpected category: %s", meal.Items[0].Category)
	}
	if meal.TotalCalories != 523.5 {
		t.Fatalf("unexpected total calories: %v", meal.TotalCalories)
	}
	if meal.Items[2].Calories != 26.5 {
		t.Fatalf("expected banana calories from macros, got %v", meal.Items[2].Calories)
	}
	if meal.EatenAt != "2026-08-05" {
		t.Fatalf("unexpected eaten_at: %s", meal.EatenAt)
	}
}

func TestDecodeAndValidate_StripsMarkdownFence(t *testing.T) {
	content := "```json\n{\"total_calories\":100,\"total_protein\":10,\"total_fat\":5,\"total_carbs\":8,\"items\":[{\"name\":\"Хліб\",\"weight_g\":40,\"calories\":100,\"protein\":10,\"fat\":5,\"carbs\":8,\"category\":\"fast_acting_carbs\"}]}\n```"

	meal, err := DecodeAndValidate(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meal.Items[0].Name != "Хліб" {
		t.Fatalf("unexpected name: %s", meal.Items[0].Name)
	}
}

func TestDecodeAndValidate_EmptyItems(t *testing.T) {
	content := `{"total_calories":0,"total_protein":0,"total_fat":0,"total_carbs":0,"items":[]}`
	_, err := DecodeAndValidate(content)
	if err == nil {
		t.Fatal("expected error for empty items")
	}
}

func TestDecodeAndValidate_NegativeValues(t *testing.T) {
	content := `{"total_calories":-1,"total_protein":0,"total_fat":0,"total_carbs":0,"items":[{"name":"X","weight_g":10,"calories":10,"protein":1,"fat":1,"carbs":1,"category":"lipids"}]}`
	_, err := DecodeAndValidate(content)
	if err == nil {
		t.Fatal("expected error for negative totals")
	}
}

func TestDecodeAndValidate_EmptyName(t *testing.T) {
	content := `{"total_calories":10,"total_protein":1,"total_fat":1,"total_carbs":1,"items":[{"name":"","weight_g":10,"calories":10,"protein":1,"fat":1,"carbs":1,"category":"lipids"}]}`
	_, err := DecodeAndValidate(content)
	if err == nil {
		t.Fatal("expected error for empty item name")
	}
}

func TestDecodeAndValidate_InvalidCategory(t *testing.T) {
	content := `{"total_calories":10,"total_protein":1,"total_fat":1,"total_carbs":1,"items":[{"name":"X","weight_g":10,"calories":10,"protein":1,"fat":1,"carbs":1,"category":"junk"}]}`
	_, err := DecodeAndValidate(content)
	if err == nil {
		t.Fatal("expected error for invalid category")
	}
}

func TestDecodeParseResult_MicronutrientCategory(t *testing.T) {
	content := `{
  "status": "ok",
  "total_calories": 0,
  "total_protein": 0,
  "total_fat": 0,
  "total_carbs": 0,
  "eaten_at": "2026-11-28",
  "items": [{
    "name": "Цинк піколінат",
    "weight_g": 0,
    "calories": 0,
    "protein": 0,
    "fat": 0,
    "carbs": 0,
    "category": "micronutrient",
    "micronutrients": {"zinc": 15}
  }]
}`
	result, err := DecodeParseResult(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Meal.Items[0].Category != "micronutrient" {
		t.Fatalf("expected micronutrient category, got %q", result.Meal.Items[0].Category)
	}
}

func TestDecodeParseResult_NormalizesSupplementAlias(t *testing.T) {
	content := `{
  "status": "ok",
  "total_calories": 0,
  "total_protein": 0,
  "total_fat": 0,
  "total_carbs": 0,
  "eaten_at": "2026-11-28",
  "items": [{
    "name": "D3",
    "weight_g": 0,
    "calories": 0,
    "protein": 0,
    "fat": 0,
    "carbs": 0,
    "category": "supplement",
    "micronutrients": {"vitamin_d": 100}
  }]
}`
	result, err := DecodeParseResult(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Meal.Items[0].Category != "micronutrient" {
		t.Fatalf("expected normalized micronutrient, got %q", result.Meal.Items[0].Category)
	}
}

func TestDecodeParseResult_Clarification(t *testing.T) {
	content := `{
  "status": "needs_clarification",
  "question": "Скільки грамів курки?",
  "options": ["120 г курки", "180 г курки", "250 г курки"]
}`
	result, err := DecodeParseResult(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.NeedsClarification() {
		t.Fatal("expected clarification")
	}
	if result.Clarification.Question != "Скільки грамів курки?" {
		t.Fatalf("unexpected question: %s", result.Clarification.Question)
	}
	if len(result.Clarification.Options) != 3 {
		t.Fatalf("expected 3 options, got %d", len(result.Clarification.Options))
	}
}

func TestDecodeParseResult_KeepsSingleQuestion(t *testing.T) {
	content := `{
  "status": "needs_clarification",
  "question": "Скільки грамів творожного тіста?\nСкільки грамів четвертинки курячої?",
  "options": ["150 г", "200 г", "250 г"]
}`
	result, err := DecodeParseResult(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Clarification.Question != "Скільки грамів творожного тіста?" {
		t.Fatalf("unexpected question: %s", result.Clarification.Question)
	}
}

func TestMergeClarificationText_PrefersFullResubmit(t *testing.T) {
	previous := "омлет\nСкільки грамів омлету?\n200г"
	reply := "Сьогодні їв омлет із 3 яєць 200г\nТворожне тісто 200г\nКус кус 150г"
	got := MergeClarificationText(previous, reply)
	if got != reply {
		t.Fatalf("expected full resubmit to replace previous, got %q", got)
	}
}

func TestMergeClarificationText_AppendsShortAnswer(t *testing.T) {
	previous := "омлет і курка"
	reply := "150 г курки"
	got := MergeClarificationText(previous, reply)
	if got != previous+"\n"+reply {
		t.Fatalf("unexpected merge: %q", got)
	}
}

func TestMergeClarificationAnswer_IncludesQuestion(t *testing.T) {
	previous := "омлет і курка"
	question := "Скільки грамів курки?"
	reply := "150 г"
	got := MergeClarificationAnswer(previous, question, reply)
	want := previous + "\nУточнення: " + question + " → " + reply
	if got != want {
		t.Fatalf("unexpected merge: %q", got)
	}
}

func TestDecodeParseResult_OkWithMicros(t *testing.T) {
	content := `{
  "status": "ok",
  "total_calories": 100,
  "total_protein": 10,
  "total_fat": 5,
  "total_carbs": 8,
  "eaten_at": "2026-10-25",
  "items": [{
    "name": "Хліб",
    "weight_g": 40,
    "calories": 100,
    "protein": 10,
    "fat": 5,
    "carbs": 8,
    "category": "fast_acting_carbs",
    "micronutrients": {"fiber": 2, "iron": 0.4, "unknown": 9}
  }]
}`
	result, err := DecodeParseResult(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NeedsClarification() {
		t.Fatal("did not expect clarification")
	}
	if result.Meal.Items[0].Micronutrients["fiber"] != 2 {
		t.Fatalf("expected fiber 2, got %v", result.Meal.Items[0].Micronutrients)
	}
	if _, ok := result.Meal.Items[0].Micronutrients["unknown"]; ok {
		t.Fatal("unknown nutrient should be dropped")
	}
}

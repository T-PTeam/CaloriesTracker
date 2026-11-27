package domain

import (
	"encoding/json"
	"strings"
	"time"
)

const (
	GoalCut            = "cut"
	GoalLeanBulk       = "lean_bulk"
	GoalMaintain       = "maintain"
	GoalAggressiveBulk = "aggressive_bulk"
)

var ValidGoals = map[string]struct{}{
	GoalCut:            {},
	GoalLeanBulk:       {},
	GoalMaintain:       {},
	GoalAggressiveBulk: {},
}

func IsValidGoal(goal string) bool {
	_, ok := ValidGoals[goal]
	return ok
}

func NormalizeGoal(goal string) string {
	goal = strings.TrimSpace(strings.ToLower(goal))
	if IsValidGoal(goal) {
		return goal
	}
	return GoalMaintain
}

func GoalCalorieFactor(goal string) float64 {
	switch NormalizeGoal(goal) {
	case GoalCut:
		return 0.85
	case GoalLeanBulk:
		return 1.10
	case GoalAggressiveBulk:
		return 1.20
	default:
		return 1.0
	}
}

type NutrientMeta struct {
	Key    string
	Unit   string
	NameEN string
	NameUK string
}

var NutrientCatalog = []NutrientMeta{
	{Key: "vitamin_a", Unit: "mcg", NameEN: "Vitamin A", NameUK: "Вітамін A"},
	{Key: "vitamin_c", Unit: "mg", NameEN: "Vitamin C", NameUK: "Вітамін C"},
	{Key: "vitamin_d", Unit: "mcg", NameEN: "Vitamin D", NameUK: "Вітамін D"},
	{Key: "vitamin_e", Unit: "mg", NameEN: "Vitamin E", NameUK: "Вітамін E"},
	{Key: "vitamin_k", Unit: "mcg", NameEN: "Vitamin K", NameUK: "Вітамін K"},
	{Key: "vitamin_b1", Unit: "mg", NameEN: "Vitamin B1", NameUK: "Вітамін B1"},
	{Key: "vitamin_b2", Unit: "mg", NameEN: "Vitamin B2", NameUK: "Вітамін B2"},
	{Key: "vitamin_b3", Unit: "mg", NameEN: "Vitamin B3", NameUK: "Вітамін B3"},
	{Key: "vitamin_b6", Unit: "mg", NameEN: "Vitamin B6", NameUK: "Вітамін B6"},
	{Key: "vitamin_b9", Unit: "mcg", NameEN: "Folate (B9)", NameUK: "Фолат (B9)"},
	{Key: "vitamin_b12", Unit: "mcg", NameEN: "Vitamin B12", NameUK: "Вітамін B12"},
	{Key: "iron", Unit: "mg", NameEN: "Iron", NameUK: "Залізо"},
	{Key: "calcium", Unit: "mg", NameEN: "Calcium", NameUK: "Кальцій"},
	{Key: "magnesium", Unit: "mg", NameEN: "Magnesium", NameUK: "Магній"},
	{Key: "zinc", Unit: "mg", NameEN: "Zinc", NameUK: "Цинк"},
	{Key: "potassium", Unit: "mg", NameEN: "Potassium", NameUK: "Калій"},
	{Key: "sodium", Unit: "mg", NameEN: "Sodium", NameUK: "Натрій"},
	{Key: "selenium", Unit: "mcg", NameEN: "Selenium", NameUK: "Селен"},
	{Key: "iodine", Unit: "mcg", NameEN: "Iodine", NameUK: "Йод"},
	{Key: "copper", Unit: "mg", NameEN: "Copper", NameUK: "Мідь"},
	{Key: "omega3", Unit: "mg", NameEN: "Omega-3", NameUK: "Омега-3"},
	{Key: "fiber", Unit: "g", NameEN: "Fiber", NameUK: "Клітковина"},
}

var nutrientKeys = func() map[string]NutrientMeta {
	out := make(map[string]NutrientMeta, len(NutrientCatalog))
	for _, item := range NutrientCatalog {
		out[item.Key] = item
	}
	return out
}()

func NutrientByKey(key string) (NutrientMeta, bool) {
	meta, ok := nutrientKeys[key]
	return meta, ok
}

func NutrientUnit(key string) string {
	if meta, ok := NutrientByKey(key); ok {
		return meta.Unit
	}
	return ""
}

type MicroTarget struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type MicroTargets map[string]MicroTarget

type MicroAmounts map[string]float64

func EmptyMicroTargets() MicroTargets {
	return make(MicroTargets)
}

func EmptyMicroAmounts() MicroAmounts {
	return make(MicroAmounts)
}

func SanitizeMicroAmounts(raw map[string]float64) MicroAmounts {
	out := EmptyMicroAmounts()
	if raw == nil {
		return out
	}
	for key, value := range raw {
		if _, ok := NutrientByKey(key); !ok {
			continue
		}
		if value < 0 {
			continue
		}
		out[key] = value
	}
	return out
}

func SumMicroAmounts(items ...MicroAmounts) MicroAmounts {
	out := EmptyMicroAmounts()
	for _, amounts := range items {
		for key, value := range amounts {
			out[key] += value
		}
	}
	return out
}

func DecodeMicroTargets(raw []byte) MicroTargets {
	if len(raw) == 0 {
		return EmptyMicroTargets()
	}
	var parsed MicroTargets
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return EmptyMicroTargets()
	}
	out := EmptyMicroTargets()
	for key, target := range parsed {
		meta, ok := NutrientByKey(key)
		if !ok {
			continue
		}
		if target.Value < 0 {
			continue
		}
		unit := strings.TrimSpace(target.Unit)
		if unit == "" {
			unit = meta.Unit
		}
		out[key] = MicroTarget{Value: target.Value, Unit: unit}
	}
	return out
}

func EncodeMicroTargets(targets MicroTargets) []byte {
	if targets == nil {
		targets = EmptyMicroTargets()
	}
	body, err := json.Marshal(targets)
	if err != nil {
		return []byte("{}")
	}
	return body
}

func DecodeMicroAmounts(raw []byte) MicroAmounts {
	if len(raw) == 0 {
		return EmptyMicroAmounts()
	}
	var parsed map[string]float64
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return EmptyMicroAmounts()
	}
	return SanitizeMicroAmounts(parsed)
}

func EncodeMicroAmounts(amounts MicroAmounts) []byte {
	if amounts == nil {
		amounts = EmptyMicroAmounts()
	}
	body, err := json.Marshal(amounts)
	if err != nil {
		return []byte("{}")
	}
	return body
}

type Clarification struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type ParseResult struct {
	Meal          ParsedMeal
	Clarification *Clarification
}

func (p ParseResult) NeedsClarification() bool {
	return p.Clarification != nil
}

type PendingClarification struct {
	TelegramID    int64
	RawText       string
	Question      string
	Options       []string
	AskCount      int
	AwaitingOther bool
	ExpiresAt     time.Time
}

type DailyAdvice struct {
	UserID    int64     `json:"user_id,omitempty"`
	Day       time.Time `json:"day"`
	Body      string    `json:"body"`
	Lang      string    `json:"lang"`
	CreatedAt time.Time `json:"created_at"`
}

type MicroDayStat struct {
	Date      time.Time                    `json:"date"`
	DayKey    string                       `json:"day"`
	Nutrients map[string]MicroNutrientStat `json:"nutrients"`
}

type MicroNutrientStat struct {
	Consumed float64 `json:"consumed"`
	Target   float64 `json:"target"`
	Unit     string  `json:"unit"`
}

type MicroStatsSummary struct {
	From    time.Time      `json:"from"`
	To      time.Time      `json:"to"`
	Targets MicroTargets   `json:"targets"`
	Daily   []MicroDayStat `json:"daily"`
}

type ReminderUser struct {
	ID         int64
	TelegramID int64
	Language   string
}

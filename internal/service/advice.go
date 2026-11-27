package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/nutrition"
	"github.com/root1/calories-tracker/internal/parser"
)

type AdviceStore interface {
	FindUserByID(ctx context.Context, userID int64) (domain.User, error)
	LatestAdvice(ctx context.Context, userID int64) (domain.DailyAdvice, error)
	UpsertDailyAdvice(ctx context.Context, advice domain.DailyAdvice) error
	UpdateUserMicroTargets(ctx context.Context, userID int64, targets domain.MicroTargets) (domain.User, error)
}

type AdviceService struct {
	store  AdviceStore
	meals  *MealService
	ai     parser.NutritionAI
	profile *ProfileService
}

func NewAdviceService(store AdviceStore, meals *MealService, profile *ProfileService, ai parser.NutritionAI) *AdviceService {
	return &AdviceService{store: store, meals: meals, profile: profile, ai: ai}
}

func (s *AdviceService) Latest(ctx context.Context, userID int64) (*domain.DailyAdvice, error) {
	advice, err := s.store.LatestAdvice(ctx, userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, nil
		}
		return nil, fmt.Errorf("latest advice: %w", err)
	}
	return &advice, nil
}

func (s *AdviceService) Generate(ctx context.Context, userID int64) (*domain.DailyAdvice, error) {
	user, err := s.store.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Profile().IsComplete() && s.profile != nil {
		updated, err := s.profile.RefreshMicroTargets(ctx, user)
		if err == nil {
			user = updated
		}
	}

	loc := parser.MealLocation()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)
	from := yesterday.UTC()
	to := today.UTC()
	yesterdayKey := yesterday.Format("2006-01-02")

	summary, err := s.meals.GetStats(ctx, user.ID, from, to)
	if err != nil {
		return nil, err
	}
	microStats, err := s.meals.GetMicroStats(ctx, user.ID, from, to)
	if err != nil {
		return nil, err
	}
	intake := domain.EmptyMicroAmounts()
	for _, day := range microStats.Daily {
		if day.DayKey == yesterdayKey {
			for key, stat := range day.Nutrients {
				intake[key] = stat.Consumed
			}
		}
	}

	var targets domain.DailyTargets
	if user.Profile().IsComplete() {
		if calculated, err := nutrition.CalculateDailyTargets(user.Profile()); err == nil {
			targets = calculated
		}
	}

	lang := domain.NormalizeLanguage(user.Language)
	adviceText := FallbackAdvice(lang, summary.MealCount)
	if s.ai != nil && user.Profile().IsComplete() {
		aiCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		generated, err := s.ai.GenerateAdvice(aiCtx, parser.AdviceInput{
			Lang:     lang,
			Day:      yesterdayKey,
			Profile:  user.Profile(),
			Targets:  targets,
			Micros:   user.MicroTargets,
			Calories: summary.TotalCalories,
			Protein:  summary.TotalProtein,
			Fat:      summary.TotalFat,
			Carbs:    summary.TotalCarbs,
			Intake:   intake,
		})
		cancel()
		if err != nil {
			return nil, fmt.Errorf("generate advice: %w", err)
		}
		adviceText = generated
	}

	advice := domain.DailyAdvice{
		UserID: user.ID,
		Day:    yesterday,
		Body:   adviceText,
		Lang:   lang,
	}
	if err := s.store.UpsertDailyAdvice(ctx, advice); err != nil {
		return nil, err
	}
	return &advice, nil
}

func FallbackAdvice(lang string, meals int) string {
	if lang == domain.LangEN {
		if meals == 0 {
			return "No meals logged yesterday\n- Log breakfast, lunch and dinner with grams\n- Open vitamins and minerals on the dashboard after logging\n- Keep the 9pm reminder on"
		}
		return "Quick check\n- Keep logging meals with grams\n- Compare protein to your target on the trend chart\n- Check vitamin and mineral gaps under the chart"
	}
	if meals == 0 {
		return "Вчора не було записів\n- Запиши сніданок, обід і вечерю з грамами\n- Після запису відкрий розділ вітамінів і мінералів\n- Залиш нагадування о 21:00 увімкненим"
	}
	return "Швидка перевірка\n- Продовжуй записувати страви з грамами\n- Звір білок із нормою на графіку динаміки\n- Переглянь нестачу вітамінів і мінералів під графіком"
}

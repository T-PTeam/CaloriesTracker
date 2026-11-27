package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/nutrition"
	"github.com/root1/calories-tracker/internal/parser"
	"github.com/root1/calories-tracker/internal/service"
	"github.com/root1/calories-tracker/internal/storage/postgres"
	"github.com/root1/calories-tracker/internal/telegram"
)

type Locker interface {
	TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
}

type Scheduler struct {
	store   *postgres.Store
	meals   *service.MealService
	profile *service.ProfileService
	ai      parser.NutritionAI
	body    *service.BodyService
	bot     *telegram.BotClient
	locker  Locker
	logger  *slog.Logger
}

func New(
	store *postgres.Store,
	meals *service.MealService,
	profile *service.ProfileService,
	ai parser.NutritionAI,
	body *service.BodyService,
	bot *telegram.BotClient,
	locker Locker,
	logger *slog.Logger,
) *Scheduler {
	return &Scheduler{
		store:   store,
		meals:   meals,
		profile: profile,
		ai:      ai,
		body:    body,
		bot:     bot,
		locker:  locker,
		logger:  logger,
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	s.tick(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	if s.locker != nil {
		ok, err := s.locker.TryLock(ctx, "lock:scheduler", 25*time.Second)
		if err != nil || !ok {
			if err != nil {
				s.logger.Error("scheduler lock", "err", err)
			}
			return
		}
	}
	now := time.Now().In(parser.MealLocation())
	day := now.Format("2006-01-02")

	if now.Hour() > 21 || now.Hour() == 21 {
		if err := s.runReminder(ctx, day); err != nil {
			s.logger.Error("meal reminder job", "err", err, "day", day)
		}
	}
	if now.Hour() > 0 || now.Minute() >= 10 {
		if err := s.runAdvice(ctx, day); err != nil {
			s.logger.Error("daily advice job", "err", err, "day", day)
		}
	}
	if now.Hour() > 7 || (now.Hour() == 7 && now.Minute() >= 0) {
		if err := s.runGoogleFitSync(ctx, day); err != nil {
			s.logger.Error("google fit sync job", "err", err, "day", day)
		}
	}
}

func (s *Scheduler) runGoogleFitSync(ctx context.Context, day string) error {
	if s.body == nil {
		return nil
	}
	claimed, err := s.store.ClaimJobRun(ctx, "google_fit_sync", day)
	if err != nil || !claimed {
		return err
	}
	s.body.SyncAllGoogle(ctx)
	return nil
}

func (s *Scheduler) runReminder(ctx context.Context, day string) error {
	claimed, err := s.store.ClaimJobRun(ctx, "meal_reminder", day)
	if err != nil || !claimed {
		return err
	}
	users, err := s.store.ListReminderUsers(ctx)
	if err != nil {
		return err
	}
	for _, user := range users {
		lang := domain.NormalizeLanguage(user.Language)
		text := "Не забудь залогувати сьогоднішні прийоми їжі."
		if lang == domain.LangEN {
			text = "Don't forget to log today's meals."
		}
		if err := s.bot.SendMessage(ctx, user.TelegramID, text); err != nil {
			s.logger.Error("send reminder", "err", err, "user_id", user.ID)
		}
	}
	return nil
}

func (s *Scheduler) runAdvice(ctx context.Context, day string) error {
	claimed, err := s.store.ClaimJobRun(ctx, "daily_advice", day)
	if err != nil || !claimed {
		return err
	}
	users, err := s.store.ListAdviceUsers(ctx)
	if err != nil {
		return err
	}
	loc := parser.MealLocation()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)
	from := yesterday.UTC()
	to := today.UTC()
	yesterdayKey := yesterday.Format("2006-01-02")

	for _, user := range users {
		if err := s.adviseUser(ctx, user, yesterday, yesterdayKey, from, to); err != nil {
			s.logger.Error("user advice", "err", err, "user_id", user.ID)
		}
	}
	return nil
}

func (s *Scheduler) adviseUser(
	ctx context.Context,
	user domain.User,
	yesterday time.Time,
	yesterdayKey string,
	from, to time.Time,
) error {
	if user.Profile().IsComplete() {
		updated, err := s.profile.RefreshMicroTargets(ctx, user)
		if err == nil {
			user = updated
		}
	}

	summary, err := s.meals.GetStats(ctx, user.ID, from, to)
	if err != nil {
		return err
	}
	microStats, err := s.meals.GetMicroStats(ctx, user.ID, from, to)
	if err != nil {
		return err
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
	adviceText := service.FallbackAdvice(lang, summary.MealCount)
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
			s.logger.Error("generate advice", "err", err, "user_id", user.ID)
		} else {
			adviceText = generated
		}
	}

	if err := s.store.UpsertDailyAdvice(ctx, domain.DailyAdvice{
		UserID: user.ID,
		Day:    yesterday,
		Body:   adviceText,
		Lang:   lang,
	}); err != nil {
		return err
	}

	prefix := "Порада за " + yesterday.Format("02.01") + ":\n"
	if lang == domain.LangEN {
		prefix = "Advice for " + yesterday.Format("02 Jan") + ":\n"
	}
	if err := s.bot.SendMessage(ctx, user.TelegramID, prefix+adviceText); err != nil {
		return fmt.Errorf("send advice: %w", err)
	}
	return nil
}

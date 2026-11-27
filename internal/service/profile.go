package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/nutrition"
	"github.com/root1/calories-tracker/internal/parser"
)

var (
	ErrInvalidProfile = errors.New("invalid profile")
)

type ProfileStore interface {
	FindUserByID(ctx context.Context, userID int64) (domain.User, error)
	UpdateUserProfile(ctx context.Context, userID int64, profile domain.UserProfile) (domain.User, error)
	UpdateUserMicroTargets(ctx context.Context, userID int64, targets domain.MicroTargets) (domain.User, error)
}

type ProfileService struct {
	store ProfileStore
	ai    parser.NutritionAI
}

func NewProfileService(store ProfileStore, ai parser.NutritionAI) *ProfileService {
	return &ProfileService{store: store, ai: ai}
}

type ProfileResponse struct {
	WeightKg            *float64             `json:"weight_kg"`
	HeightCm            *float64             `json:"height_cm"`
	Age                 *int                 `json:"age"`
	Sex                 string               `json:"sex"`
	ActivityLevel       string               `json:"activity_level"`
	Goal                string               `json:"goal"`
	GoalWeightKg        *float64             `json:"goal_weight_kg"`
	BodyFatPct          *float64             `json:"body_fat_pct"`
	TrainingDaysPerWeek *int                 `json:"training_days_per_week"`
	RemindersEnabled    bool                 `json:"reminders_enabled"`
	MicroTargets        domain.MicroTargets  `json:"micro_targets"`
	DailyTargets        *domain.DailyTargets `json:"daily_targets"`
}

func (s *ProfileService) Get(ctx context.Context, userID int64) (ProfileResponse, error) {
	user, err := s.store.FindUserByID(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}
	return toProfileResponse(user), nil
}

func (s *ProfileService) Update(ctx context.Context, userID int64, profile domain.UserProfile) (ProfileResponse, error) {
	profile, err := normalizeProfile(profile)
	if err != nil {
		return ProfileResponse{}, err
	}
	user, err := s.store.UpdateUserProfile(ctx, userID, profile)
	if err != nil {
		return ProfileResponse{}, err
	}
	user = s.refreshMicroTargets(ctx, user)
	return toProfileResponse(user), nil
}

func (s *ProfileService) RefreshMicroTargets(ctx context.Context, user domain.User) (domain.User, error) {
	if !user.Profile().IsComplete() {
		return user, nil
	}
	targets := nutrition.DefaultMicroTargets(user.Profile())
	if s.ai != nil {
		aiCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		estimated, err := s.ai.EstimateMicroTargets(aiCtx, user.Profile())
		if err == nil {
			targets = nutrition.ClampMicroTargets(user.Profile(), estimated)
		}
	}
	return s.store.UpdateUserMicroTargets(ctx, user.ID, targets)
}

func (s *ProfileService) refreshMicroTargets(ctx context.Context, user domain.User) domain.User {
	updated, err := s.RefreshMicroTargets(ctx, user)
	if err != nil {
		return user
	}
	return updated
}

func toProfileResponse(user domain.User) ProfileResponse {
	resp := ProfileResponse{
		WeightKg:            user.WeightKg,
		HeightCm:            user.HeightCm,
		Age:                 user.Age,
		Sex:                 user.Sex,
		ActivityLevel:       user.ActivityLevel,
		Goal:                domain.NormalizeGoal(user.Goal),
		GoalWeightKg:        user.GoalWeightKg,
		BodyFatPct:          user.BodyFatPct,
		TrainingDaysPerWeek: user.TrainingDaysPerWeek,
		RemindersEnabled:    user.RemindersEnabled,
		MicroTargets:        user.MicroTargets,
	}
	if resp.MicroTargets == nil {
		resp.MicroTargets = domain.EmptyMicroTargets()
	}
	if user.Profile().IsComplete() {
		targets, err := nutrition.CalculateDailyTargets(user.Profile())
		if err == nil {
			resp.DailyTargets = &targets
		}
		if len(resp.MicroTargets) == 0 {
			resp.MicroTargets = nutrition.DefaultMicroTargets(user.Profile())
		}
	}
	return resp
}

func normalizeProfile(profile domain.UserProfile) (domain.UserProfile, error) {
	profile.Sex = strings.TrimSpace(strings.ToLower(profile.Sex))
	profile.ActivityLevel = strings.TrimSpace(strings.ToLower(profile.ActivityLevel))
	profile.Goal = domain.NormalizeGoal(profile.Goal)

	if profile.WeightKg == nil || profile.HeightCm == nil || profile.Age == nil {
		return domain.UserProfile{}, fmt.Errorf("%w: weight, height and age are required", ErrInvalidProfile)
	}
	if *profile.WeightKg <= 0 || *profile.WeightKg >= 500 {
		return domain.UserProfile{}, fmt.Errorf("%w: weight must be between 0 and 500 kg", ErrInvalidProfile)
	}
	if *profile.HeightCm <= 0 || *profile.HeightCm >= 300 {
		return domain.UserProfile{}, fmt.Errorf("%w: height must be between 0 and 300 cm", ErrInvalidProfile)
	}
	if *profile.Age < 10 || *profile.Age > 120 {
		return domain.UserProfile{}, fmt.Errorf("%w: age must be between 10 and 120", ErrInvalidProfile)
	}
	if !domain.IsValidSex(profile.Sex) {
		return domain.UserProfile{}, fmt.Errorf("%w: sex must be male or female", ErrInvalidProfile)
	}
	if !domain.IsValidActivityLevel(profile.ActivityLevel) {
		return domain.UserProfile{}, fmt.Errorf("%w: invalid activity level", ErrInvalidProfile)
	}
	if profile.GoalWeightKg != nil && (*profile.GoalWeightKg <= 0 || *profile.GoalWeightKg >= 500) {
		return domain.UserProfile{}, fmt.Errorf("%w: goal weight must be between 0 and 500 kg", ErrInvalidProfile)
	}
	if profile.BodyFatPct != nil && (*profile.BodyFatPct <= 0 || *profile.BodyFatPct >= 70) {
		return domain.UserProfile{}, fmt.Errorf("%w: body fat must be between 0 and 70 percent", ErrInvalidProfile)
	}
	if profile.TrainingDaysPerWeek != nil && (*profile.TrainingDaysPerWeek < 0 || *profile.TrainingDaysPerWeek > 7) {
		return domain.UserProfile{}, fmt.Errorf("%w: training days must be between 0 and 7", ErrInvalidProfile)
	}
	return profile, nil
}

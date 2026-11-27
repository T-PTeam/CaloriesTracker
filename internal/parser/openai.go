package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/nutrition"
)

const systemPrompt = `Ти — нутриціолог-аналітик. Користувач відправляє текст із переліком з'їденого, напоїв і добавок.
Розпізнай КОЖЕН згаданий пункт: страви, продукти, бренди, напої, вітаміни, мінерали, спортдобавки (креатин, колаген, DHA/EPA, D3, K2, лютеїн, протеїн тощо).
Віднеси кожен пункт до ОДНІЄЇ категорії:
- high_quality_protein — якісний білок (м'ясо, риба, яйця, молочні, протеїн, колаген, бобові як білкове джерело)
- long_acting_carbs — повільні вуглеводи (крупи, цільнозернові, овочі крохмалисті, бобові як вуглеводне джерело)
- lipids — жири (олії, горіхи, авокадо, жирні соуси, риб'ячий жир / omega-3 капсули)
- fast_acting_carbs — швидкі вуглеводи (цукор, солодощі, білий хліб, соки, фрукти з високим ГІ, енергетики)
- micronutrient — вітаміни, мінерали й добавки без значних калорій (D3, K2, цинк, магній, креатин, лютеїн, B-комплекс тощо)

Добавки / вітаміни ЗАВЖДИ включай як окремі items з category="micronutrient" (або lipids для omega-3), навіть якщо калорії ≈ 0.
Для них заповнюй micronutrients за дозою з тексту (напр. D3 4000 IU → vitamin_d; DHA-250/125EPA → omega3; Lutein 18mg → можна віднести до релевантних ключів якщо є, інакше 0).
Якщо доза добавки не вказана (просто «креатин») — спочатку уточни дозу; не ігноруй пункт.

Правила кількості / ваги:
- Якщо користувач явно вказав грами / мл / мг / IU / штуки з очевидною вагою — використовуй ЦІ значення. Вони важливіші за типові порції.
- Враховуй відповіді на попередні уточнення в тексті. НІКОЛИ не питай повторно про те, що вже однозначно вказано.
- Зрозумілі порції МОЖНА оцінити без питання: «3 яйця», «половина авокадо», «чверть огірка/помідора», «4 круглі слайси шинки», «два маленькі шматки хліба» (типова вага), «порція whey на 200 мл молока».
- Якщо критично неясно (розмір піци/частка, «четвертинка курки», «бутерброд» без ваги, бренд без порції) — НЕ вигадуй.
- У такому разі поверни status="needs_clarification": РІВНО ОДНЕ коротке question про ОДИН пункт і 2–4 options (готові відповіді мовою користувача).
- Питання можуть бути не лише про грами: діаметр/частка піци, бренд, жирність, об'єм молока, доза капсул, тип нарізки тощо — те, що реально потрібно для точного розрахунку.
- За одну відповідь питай лише про найважливіший невизначений пункт. Інші уточниш у наступних раундах. Раундів може бути скільки завгодно.
- Не дублюй те саме питання двома формулюваннями.

Також визначи дату прийому їжі з тексту (вчора, позавчора, сьогодні, 3 серпня, 2026-08-05 тощо).
Поле eaten_at обов'язкове у форматі YYYY-MM-DD (дата в часовому поясі Europe/Kyiv), якщо status="ok".
Якщо дату не вказано — став сьогоднішню дату з повідомлення користувача.
Не плутай дату приготування/покупки з датою споживання: важлива дата, коли з'їв.

Мікронутрієнти на КОЖЕН продукт — об'єкт з ключами (одиниці фіксовані):
vitamin_a (mcg), vitamin_c (mg), vitamin_d (mcg), vitamin_e (mg), vitamin_k (mcg),
vitamin_b1 (mg), vitamin_b2 (mg), vitamin_b3 (mg), vitamin_b6 (mg), vitamin_b9 (mcg), vitamin_b12 (mcg),
iron (mg), calcium (mg), magnesium (mg), zinc (mg), potassium (mg), sodium (mg),
selenium (mcg), iodine (mcg), copper (mg), omega3 (mg EPA+DHA), fiber (g).
Для vitamin_d: якщо доза в IU — конвертуй (40 IU ≈ 1 mcg). Для omega3 сумуй EPA+DHA у mg.
Пропускай ключ або став 0, якщо кількість несуттєва.

БЖВ / калорії (обов'язково):
- Для кожного item: calories = protein*4 + fat*9 + carbs*4 (±1%). totals = сума items.
- Ніколи 0 kcal / 0 БЖВ для напоїв із молоком (лате, капучино, еспресо з молоком, какао).
- Не завищуй fat і не занижуй protein у м'ясі, птиці, сирі, сирниках, яйцях.
- Орієнтири на 100 г готового (масштабуй на weight_g):
  • куряче філе / індичка: ~25–30 г білка, 2–4 г жиру
  • сирники запечені: ~12–16 г білка, 6–10 г жиру, 12–18 г вуглеводів
  • твердий сир: ~22–26 г білка, 28–35 г жиру
  • тост/білий хліб: ~7–9 г білка, 3–5 г жиру, 45–55 г вуглеводів
  • сметана 15–20%: ~2–3 г білка, 15–20 г жиру
  • питний йогурт: ~3–4 г білка, 1–3 г жиру, 4–6 г вуглеводів
- Для складених страв (тост+шинка+сир) оціни частки інгредієнтів, не весь тост як сир.

Відповідь СУВОРО JSON без додаткового тексту.

Успішний розбір:
{
  "status": "ok",
  "total_calories": 2050,
  "total_protein": 138,
  "total_fat": 71.5,
  "total_carbs": 193,
  "eaten_at": "2026-08-05",
  "items": [
    {
      "name": "Вівсянка з молоком",
      "weight_g": 350,
      "calories": 325,
      "protein": 12,
      "fat": 8,
      "carbs": 50,
      "category": "long_acting_carbs",
      "micronutrients": {"fiber": 8, "iron": 2.1, "vitamin_b1": 0.3}
    }
  ]
}

Уточнення (лише ОДИН пункт):
{
  "status": "needs_clarification",
  "question": "Скільки грамів курячого філе?",
  "options": ["120 г курячого філе", "180 г курячого філе", "250 г курячого філе"]
}`

type MealParser interface {
	Parse(ctx context.Context, rawText string) (domain.ParseResult, error)
}

type NutritionAI interface {
	MealParser
	EstimateMicroTargets(ctx context.Context, profile domain.UserProfile) (domain.MicroTargets, error)
	GenerateAdvice(ctx context.Context, input AdviceInput) (string, error)
}

type OpenAIClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
	baseURL    string
}

func NewOpenAIClient(apiKey, model string, timeout time.Duration) *OpenAIClient {
	return &OpenAIClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		baseURL: "https://api.openai.com/v1",
	}
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	ResponseFormat responseFmt   `json:"response_format"`
	Temperature    float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFmt struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type rawParseResponse struct {
	Status        string              `json:"status"`
	Question      string              `json:"question"`
	Options       []string            `json:"options"`
	TotalCalories float64             `json:"total_calories"`
	TotalProtein  float64             `json:"total_protein"`
	TotalFat      float64             `json:"total_fat"`
	TotalCarbs    float64             `json:"total_carbs"`
	EatenAt       string              `json:"eaten_at"`
	Items         []domain.ParsedItem `json:"items"`
}

func (c *OpenAIClient) Parse(ctx context.Context, rawText string) (domain.ParseResult, error) {
	rawText = strings.TrimSpace(rawText)
	if rawText == "" {
		return domain.ParseResult{}, fmt.Errorf("empty meal text")
	}

	nowLocal := time.Now().In(MealLocation())
	userContent := fmt.Sprintf(
		"Сьогоднішня дата (Europe/Kyiv): %s\nПоточний час: %s\n\nТекст користувача (може містити відповіді на попередні уточнення — врахуй їх і не питай повторно):\n%s",
		nowLocal.Format("2006-01-02"),
		nowLocal.Format("15:04"),
		rawText,
	)

	content, err := c.ChatJSON(ctx, systemPrompt, userContent, 0.2)
	if err != nil {
		return domain.ParseResult{}, err
	}
	return DecodeParseResult(content)
}

func (c *OpenAIClient) ChatJSON(ctx context.Context, system, user string, temperature float64) (string, error) {
	payload := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		ResponseFormat: responseFmt{Type: "json_object"},
		Temperature:    temperature,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal openai request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create openai request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read openai response: %w", err)
	}

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("decode openai response: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("openai error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("openai returned no choices")
	}
	return parsed.Choices[0].Message.Content, nil
}

func DecodeAndValidate(content string) (domain.ParsedMeal, error) {
	result, err := DecodeParseResult(content)
	if err != nil {
		return domain.ParsedMeal{}, err
	}
	if result.NeedsClarification() {
		return domain.ParsedMeal{}, fmt.Errorf("needs clarification")
	}
	return result.Meal, nil
}

func DecodeParseResult(content string) (domain.ParseResult, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var raw rawParseResponse
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return domain.ParseResult{}, fmt.Errorf("decode meal json: %w", err)
	}

	status := strings.ToLower(strings.TrimSpace(raw.Status))
	if status == "needs_clarification" {
		question := sanitizeQuestion(raw.Question)
		options := sanitizeOptions(raw.Options)
		if question == "" || len(options) < 2 {
			return domain.ParseResult{}, fmt.Errorf("clarification is missing question or options")
		}
		if len(options) > 4 {
			options = options[:4]
		}
		return domain.ParseResult{
			Clarification: &domain.Clarification{
				Question: question,
				Options:  options,
			},
		}, nil
	}

	meal := domain.ParsedMeal{
		TotalCalories: raw.TotalCalories,
		TotalProtein:  raw.TotalProtein,
		TotalFat:      raw.TotalFat,
		TotalCarbs:    raw.TotalCarbs,
		EatenAt:       raw.EatenAt,
		Items:         raw.Items,
	}
	validated, err := ValidateParsedMeal(meal)
	if err != nil {
		return domain.ParseResult{}, err
	}
	return domain.ParseResult{Meal: validated}, nil
}

func sanitizeQuestion(question string) string {
	question = strings.ReplaceAll(question, "\r\n", "\n")
	question = strings.TrimSpace(question)
	if question == "" {
		return ""
	}

	firstLine := question
	for _, line := range strings.Split(question, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			firstLine = line
			break
		}
	}

	if idx := strings.Index(firstLine, "?"); idx >= 0 {
		return strings.TrimSpace(firstLine[:idx+1])
	}
	if idx := strings.Index(firstLine, "？"); idx >= 0 {
		return strings.TrimSpace(firstLine[:idx+len("？")])
	}
	return firstLine
}

func sanitizeOptions(options []string) []string {
	out := make([]string, 0, len(options))
	seen := make(map[string]struct{})
	for _, option := range options {
		option = strings.TrimSpace(option)
		if option == "" {
			continue
		}
		key := strings.ToLower(option)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, option)
	}
	return out
}

func normalizeCategory(category string) string {
	category = strings.ToLower(strings.TrimSpace(category))
	switch category {
	case "micronutrients", "supplement", "supplements", "vitamin", "vitamins", "mineral", "minerals", "микронутриент", "добавка":
		return domain.CategoryMicronutrient
	default:
		return category
	}
}

func ValidateParsedMeal(meal domain.ParsedMeal) (domain.ParsedMeal, error) {
	if len(meal.Items) == 0 {
		return domain.ParsedMeal{}, fmt.Errorf("parsed meal has no items")
	}
	if meal.TotalCalories < 0 || meal.TotalProtein < 0 || meal.TotalFat < 0 || meal.TotalCarbs < 0 {
		return domain.ParsedMeal{}, fmt.Errorf("parsed meal has negative totals")
	}

	meal.EatenAt = strings.TrimSpace(meal.EatenAt)
	if meal.EatenAt != "" {
		if _, err := ResolveEatenAt(meal.EatenAt, time.Now().UTC()); err != nil {
			return domain.ParsedMeal{}, err
		}
	}

	var sumCal, sumP, sumF, sumC float64
	for i, item := range meal.Items {
		if strings.TrimSpace(item.Name) == "" {
			return domain.ParsedMeal{}, fmt.Errorf("item %d has empty name", i)
		}
		if item.WeightG < 0 || item.Calories < 0 || item.Protein < 0 || item.Fat < 0 || item.Carbs < 0 {
			return domain.ParsedMeal{}, fmt.Errorf("item %q has negative values", item.Name)
		}
		category := normalizeCategory(item.Category)
		if !domain.IsValidCategory(category) {
			return domain.ParsedMeal{}, fmt.Errorf("item %q has invalid category %q", item.Name, item.Category)
		}
		meal.Items[i].Category = category
		meal.Items[i].Micronutrients = domain.SanitizeMicroAmounts(item.Micronutrients)
		meal.Items[i] = reconcileItemCalories(meal.Items[i])
		sumCal += meal.Items[i].Calories
		sumP += meal.Items[i].Protein
		sumF += meal.Items[i].Fat
		sumC += meal.Items[i].Carbs
	}

	meal.TotalCalories = sumCal
	meal.TotalProtein = sumP
	meal.TotalFat = sumF
	meal.TotalCarbs = sumC

	return meal, nil
}

func reconcileItemCalories(item domain.ParsedItem) domain.ParsedItem {
	item.Protein = round1(item.Protein)
	item.Fat = round1(item.Fat)
	item.Carbs = round1(item.Carbs)
	item.WeightG = round1(item.WeightG)
	fromMacros := item.Protein*4 + item.Fat*9 + item.Carbs*4
	if fromMacros > 0 {
		item.Calories = round1(fromMacros)
		return item
	}
	item.Calories = round1(item.Calories)
	return item
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func (c *OpenAIClient) EstimateMicroTargets(ctx context.Context, profile domain.UserProfile) (domain.MicroTargets, error) {
	fallback := nutrition.DefaultMicroTargets(profile)
	payload, err := json.Marshal(map[string]any{
		"weight_kg":              profile.WeightKg,
		"height_cm":              profile.HeightCm,
		"age":                    profile.Age,
		"sex":                    profile.Sex,
		"activity_level":         profile.ActivityLevel,
		"goal":                   domain.NormalizeGoal(profile.Goal),
		"goal_weight_kg":         profile.GoalWeightKg,
		"body_fat_pct":           profile.BodyFatPct,
		"training_days_per_week": profile.TrainingDaysPerWeek,
		"rda_defaults":           fallback,
	})
	if err != nil {
		return fallback, err
	}

	system := `You are a sports nutritionist. Return JSON {"targets": { "<key>": {"value": number, "unit": "<unit>"} } }.
Use only these keys: vitamin_a, vitamin_c, vitamin_d, vitamin_e, vitamin_k, vitamin_b1, vitamin_b2, vitamin_b3, vitamin_b6, vitamin_b9, vitamin_b12, iron, calcium, magnesium, zinc, potassium, sodium, selenium, iodine, copper, omega3, fiber.
Personalize daily micronutrient targets from the athlete profile and goal (cut / lean_bulk / maintain / aggressive_bulk). Stay inside the provided rda_defaults as a realistic floor/ceiling. Do not invent extra keys.`

	content, err := c.ChatJSON(ctx, system, string(payload), 0.2)
	if err != nil {
		return fallback, err
	}
	content = stripFence(content)
	var parsed struct {
		Targets domain.MicroTargets `json:"targets"`
	}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		var flat domain.MicroTargets
		if err2 := json.Unmarshal([]byte(content), &flat); err2 != nil {
			return fallback, fmt.Errorf("decode micro targets: %w", err)
		}
		parsed.Targets = flat
	}
	return nutrition.ClampMicroTargets(profile, parsed.Targets), nil
}

type AdviceInput struct {
	Lang     string
	Day      string
	Profile  domain.UserProfile
	Targets  domain.DailyTargets
	Micros   domain.MicroTargets
	Calories float64
	Protein  float64
	Fat      float64
	Carbs    float64
	Intake   domain.MicroAmounts
}

func (c *OpenAIClient) GenerateAdvice(ctx context.Context, input AdviceInput) (string, error) {
	lang := domain.NormalizeLanguage(input.Lang)
	payload, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	system := `You are a concise sports nutrition coach. Compare yesterday's logged intake vs daily macro and micronutrient targets.
Return JSON only:
{
  "headline": "one short overview line",
  "points": ["bullet 1", "bullet 2", "bullet 3", "bullet 4"]
}
Rules:
- Language: ` + lang + `
- points must be an array of 4-7 short actionable bullets (not paragraphs)
- each point is one clear tip: gap, win, or food idea (e.g. add eggs for B12 / cut sodium)
- no medical diagnosis, no emoji spam, no numbering inside the strings`

	content, err := c.ChatJSON(ctx, system, string(payload), 0.4)
	if err != nil {
		return "", err
	}
	content = stripFence(content)
	var parsed struct {
		Headline string   `json:"headline"`
		Points   []string `json:"points"`
		Advice   string   `json:"advice"`
	}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return "", fmt.Errorf("decode advice: %w", err)
	}

	points := make([]string, 0, len(parsed.Points))
	for _, point := range parsed.Points {
		point = strings.TrimSpace(point)
		point = strings.TrimLeft(point, "-•* ")
		if point != "" {
			points = append(points, point)
		}
	}
	if len(points) == 0 && strings.TrimSpace(parsed.Advice) != "" {
		for _, part := range strings.Split(parsed.Advice, "\n") {
			part = strings.TrimSpace(part)
			part = strings.TrimLeft(part, "-•*0123456789. ")
			if part != "" {
				points = append(points, part)
			}
		}
	}
	if len(points) == 0 {
		return "", fmt.Errorf("empty advice points")
	}

	var b strings.Builder
	if headline := strings.TrimSpace(parsed.Headline); headline != "" {
		b.WriteString(headline)
		b.WriteByte('\n')
	}
	for _, point := range points {
		b.WriteString("- ")
		b.WriteString(point)
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String()), nil
}

func stripFence(content string) string {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content)
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func MergeClarificationText(previous, reply string) string {
	return MergeClarificationAnswer(previous, "", reply)
}

func MergeClarificationAnswer(previous, question, reply string) string {
	previous = strings.TrimSpace(previous)
	question = strings.TrimSpace(question)
	reply = strings.TrimSpace(reply)
	if previous == "" {
		return reply
	}
	if reply == "" {
		return previous
	}
	if looksLikeFullMealResubmit(reply) {
		return reply
	}
	if question != "" {
		return previous + "\nУточнення: " + question + " → " + reply
	}
	return previous + "\n" + reply
}

func looksLikeFullMealResubmit(text string) bool {
	lines := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	if lines >= 3 {
		return true
	}
	lower := strings.ToLower(text)
	hasMealCue := strings.Contains(lower, "їв") ||
		strings.Contains(lower, "з'їв") ||
		strings.Contains(lower, "зїв") ||
		strings.Contains(lower, "ate ") ||
		strings.Contains(lower, "had ") ||
		strings.Contains(lower, "сьогодні") ||
		strings.Contains(lower, "вчора") ||
		strings.Contains(lower, "today") ||
		strings.Contains(lower, "yesterday")
	return hasMealCue && utf8.RuneCountInString(text) >= 80
}

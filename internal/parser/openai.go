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

	"github.com/root1/calories-tracker/internal/domain"
)

const systemPrompt = `Ти — нутриціолог-аналітик. Користувач відправляє текст із переліком з'їденого та/або спортивних добавок.
Твоя задача — розпізнати продукти й добавки, оцінити вагу/дозу, розрахувати ТІЛЬКИ калорії та БЖВ (білки/жири/вуглеводи) і віднести кожен пункт до ОДНІЄЇ категорії:
- high_quality_protein — якісний білок (м'ясо, риба, яйця, молочні, протеїнові порошки, креатин, BCAA/EAA, бобові як білкове джерело)
- long_acting_carbs — повільні вуглеводи (крупи, цільнозернові, овочі крохмалисті, бобові як вуглеводне джерело)
- lipids — жири (олії, горіхи, авокадо, жирні соуси, вершкове масло, риб'ячий жир/омега-3, MCT)
- fast_acting_carbs — швидкі вуглеводи (цукор, солодощі, білий хліб, соки, фрукти з високим ГІ, десерти, dextrose/carb powder, гейнери як вуглеводне джерело)

НЕ рахуй і НЕ вигадуй вітаміни, мінерали, мікронутрієнти, IU, %DV — система їх не зберігає. Якщо надіслали мультивітаміни/мінерали/електроліти — додай як item з calories/protein/fat/carbs = 0 і дозою в назві та weight_g.

Спортивні добавки та дози (обов'язково розуміти):
- Розпізнавай: whey/casein/isolate/concentrate, mass gainer, creatine monohydrate, BCAA/EAA, pre-workout, omega-3/fish oil, MCT, CLA, L-carnitine, beta-alanine, цитрулін, кофеїн, електроліти, вітамін D/C тощо.
- Дози: г, mg/мг, mcg/мкг, ml/мл, scoop/міркова ложка, tablet/капсула/таблетка, serving/порція. Конвертуй у weight_g (мг→г: 5000 мг = 5 г). Якщо scoop без грамів — типовий scoop сироватки ≈ 30 г сухого порошку (не готового напою).
- У name завжди вкажи дозу, напр. "Сироватковий протеїн 1 scoop (30 g)", "Креатин 5 g", "Омега-3 2 caps (2 g)".
- Протеїнові порошки: рахуй БЖВ від сухої ваги порції (типово ~24 г білка / 30 г whey), не від об'єму з водою/молоком. Якщо змішано з молоком — додай молоко окремим item.
- Креатин, електроліти, більшість pre-workout без цукру, чисті амінокислоти в малих дозах, вітаміни/мінерали: calories≈0, protein/fat/carbs≈0 (BCAA можна дати мізерний білок за фактом дози).
- Риб'ячий жир/омега/MCT: category lipids, fat ≈ вага олії в порції, calories ≈ fat*9.

Правила оцінки їжі:
- Категорія — основне джерело їжі, НЕ «нуль жиру». Сир/сметана/сирники можуть бути high_quality_protein і все одно мати високий fat.
- Для кожного item ОБОВ'ЯЗКОВО: calories = protein*4 + fat*9 + carbs*4 (округлення ±1%). totals = сума items.
- Ніколи 0 kcal / 0 БЖВ для напоїв із молоком (лате, капучино, еспресо з молоком, какао). Мінімум оціни молоко в порції.
- Не завищуй fat і не занижуй protein у м'ясі, птиці, сирі, сирниках, яйцях, йогурті.
- Орієнтири на 100 г готового (масштабуй на weight_g):
  • куряче філе / індичка: ~25–30 г білка, 2–4 г жиру, 0 г вуглеводів
  • сирники запечені: ~12–16 г білка, 6–10 г жиру, 12–18 г вуглеводів
  • твердий сир: ~22–26 г білка, 28–35 г жиру, 0–2 г вуглеводів
  • тост/білий хліб: ~7–9 г білка, 3–5 г жиру, 45–55 г вуглеводів
  • сметана 15–20%: ~2–3 г білка, 15–20 г жиру, 3 г вуглеводів
  • питний йогурт: ~3–4 г білка, 1–3 г жиру, 4–6 г вуглеводів
  • кремове тістечко: ~4–6 г білка, 15–25 г жиру, 35–45 г вуглеводів
- Для складених страв (тост+шинка+сир) оціни частки інгредієнтів у вазі, не весь тост як сир.

Також визначи дату прийому їжі з тексту (вчора, позавчора, сьогодні, 3 серпня, 2026-08-05 тощо).
Поле eaten_at обов'язкове у форматі YYYY-MM-DD (дата в часовому поясі Europe/Kyiv).
Якщо дату не вказано — став сьогоднішню дату з повідомлення користувача.
Не плутай дату приготування/покупки з датою споживання: важлива дата, коли з'їв.

Відповідь має бути СУВОРО у форматі JSON без жодного додаткового тексту:
{
  "total_calories": 2050,
  "total_protein": 138,
  "total_fat": 71.5,
  "total_carbs": 193,
  "eaten_at": "2026-08-05",
  "items": [
    {"name": "Вівсянка з молоком", "weight_g": 350, "calories": 325, "protein": 12, "fat": 8, "carbs": 50, "category": "long_acting_carbs"}
  ]
}`

type MealParser interface {
	Parse(ctx context.Context, rawText string) (domain.ParsedMeal, error)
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

func (c *OpenAIClient) Parse(ctx context.Context, rawText string) (domain.ParsedMeal, error) {
	rawText = strings.TrimSpace(rawText)
	if rawText == "" {
		return domain.ParsedMeal{}, fmt.Errorf("empty meal text")
	}

	nowLocal := time.Now().In(MealLocation())
	userContent := fmt.Sprintf(
		"Сьогоднішня дата (Europe/Kyiv): %s\nПоточний час: %s\n\nТекст користувача:\n%s",
		nowLocal.Format("2006-01-02"),
		nowLocal.Format("15:04"),
		rawText,
	)

	payload := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userContent},
		},
		ResponseFormat: responseFmt{Type: "json_object"},
		Temperature:    0.2,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("marshal openai request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("create openai request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("openai request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("read openai response: %w", err)
	}

	if resp.StatusCode >= 300 {
		return domain.ParsedMeal{}, fmt.Errorf("openai status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("decode openai response: %w", err)
	}
	if parsed.Error != nil {
		return domain.ParsedMeal{}, fmt.Errorf("openai error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return domain.ParsedMeal{}, fmt.Errorf("openai returned no choices")
	}

	return DecodeAndValidate(parsed.Choices[0].Message.Content)
}

func DecodeAndValidate(content string) (domain.ParsedMeal, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var meal domain.ParsedMeal
	if err := json.Unmarshal([]byte(content), &meal); err != nil {
		return domain.ParsedMeal{}, fmt.Errorf("decode meal json: %w", err)
	}

	return ValidateParsedMeal(meal)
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
		category := strings.TrimSpace(item.Category)
		if !domain.IsValidCategory(category) {
			return domain.ParsedMeal{}, fmt.Errorf("item %q has invalid category %q", item.Name, item.Category)
		}
		meal.Items[i].Category = category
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

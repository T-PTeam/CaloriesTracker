package healthfit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/root1/calories-tracker/internal/domain"
)

const (
	fitnessBodyScope = "https://www.googleapis.com/auth/fitness.body.read"
	fitAggregateURL  = "https://www.googleapis.com/fitness/v1/users/me/dataset:aggregate"
)

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (c GoogleConfig) Enabled() bool {
	return strings.TrimSpace(c.ClientID) != "" &&
		strings.TrimSpace(c.ClientSecret) != "" &&
		strings.TrimSpace(c.RedirectURL) != ""
}

type GoogleClient struct {
	cfg    GoogleConfig
	oauth  *oauth2.Config
	client *http.Client
}

func NewGoogleClient(cfg GoogleConfig) *GoogleClient {
	return &GoogleClient{
		cfg: cfg,
		oauth: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       []string{fitnessBodyScope},
			Endpoint:     google.Endpoint,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *GoogleClient) Enabled() bool {
	return c != nil && c.cfg.Enabled()
}

func (c *GoogleClient) AuthCodeURL(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

func (c *GoogleClient) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return c.oauth.Exchange(ctx, code)
}

func (c *GoogleClient) Refresh(ctx context.Context, refreshToken string) (*oauth2.Token, error) {
	tok := &oauth2.Token{RefreshToken: refreshToken}
	src := c.oauth.TokenSource(ctx, tok)
	return src.Token()
}

type FitSample struct {
	RecordedAt   time.Time
	WeightKg     *float64
	BodyFatPct   *float64
	ExternalID   string
}

func (c *GoogleClient) FetchBodySamples(ctx context.Context, accessToken string, from, to time.Time) ([]FitSample, error) {
	payload := map[string]any{
		"aggregateBy": []map[string]string{
			{"dataTypeName": "com.google.weight"},
			{"dataTypeName": "com.google.body.fat.percentage"},
		},
		"bucketByTime": map[string]int64{
			"durationMillis": 60 * 60 * 1000,
		},
		"startTimeMillis": from.UTC().UnixMilli(),
		"endTimeMillis":   to.UTC().UnixMilli(),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fitAggregateURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("google fit aggregate %d: %s", resp.StatusCode, string(raw))
	}

	var parsed fitAggregateResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	byHour := map[int64]*FitSample{}
	for _, bucket := range parsed.Bucket {
		startMs, _ := strconv.ParseInt(bucket.StartTimeMillis, 10, 64)
		if startMs == 0 {
			continue
		}
		sample, ok := byHour[startMs]
		if !ok {
			sample = &FitSample{
				RecordedAt: time.UnixMilli(startMs).UTC(),
				ExternalID: fmt.Sprintf("gf-%d", startMs),
			}
			byHour[startMs] = sample
		}
		for _, dataset := range bucket.Dataset {
			for _, point := range dataset.Point {
				if len(point.Value) == 0 {
					continue
				}
				val := point.Value[0].FPVal
				switch {
				case strings.Contains(dataset.DataTypeName, "weight"):
					v := val
					sample.WeightKg = &v
				case strings.Contains(dataset.DataTypeName, "body.fat"):
					v := val
					if v <= 1 {
						v = v * 100
					}
					sample.BodyFatPct = &v
				}
			}
		}
	}

	out := make([]FitSample, 0, len(byHour))
	for _, sample := range byHour {
		if sample.WeightKg == nil && sample.BodyFatPct == nil {
			continue
		}
		out = append(out, *sample)
	}
	return out, nil
}

type fitAggregateResponse struct {
	Bucket []struct {
		StartTimeMillis string `json:"startTimeMillis"`
		Dataset         []struct {
			DataTypeName string `json:"dataTypeName"`
			Point        []struct {
				Value []struct {
					FPVal float64 `json:"fpVal"`
				} `json:"value"`
			} `json:"point"`
		} `json:"dataset"`
	} `json:"bucket"`
}

func TokenExpiry(tok *oauth2.Token) *time.Time {
	if tok == nil || tok.Expiry.IsZero() {
		return nil
	}
	t := tok.Expiry.UTC()
	return &t
}

func ToBodyMeasurement(userID int64, sample FitSample) domain.BodyMeasurement {
	return domain.BodyMeasurement{
		UserID:     userID,
		RecordedAt: sample.RecordedAt,
		WeightKg:   sample.WeightKg,
		BodyFatPct: sample.BodyFatPct,
		Source:     domain.BodySourceGoogleFit,
		ExternalID: sample.ExternalID,
	}
}

func WebAppRedirect(webAppURL, status string) string {
	base := strings.TrimRight(webAppURL, "/")
	if base == "" {
		base = "/"
	}
	u, err := url.Parse(base)
	if err != nil {
		return base + "/app/body?health=" + url.QueryEscape(status)
	}
	q := u.Query()
	q.Set("health", status)
	u.RawQuery = q.Encode()
	path := strings.TrimRight(u.Path, "/")
	if path == "" || path == "/" {
		u.Path = "/app/body"
	} else if !strings.HasSuffix(path, "/app/body") {
		u.Path = path + "/app/body"
	} else {
		u.Path = path
	}
	return u.String()
}

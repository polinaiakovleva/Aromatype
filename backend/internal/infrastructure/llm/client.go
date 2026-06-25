package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"aromatype/internal/domain"
)

type Client struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

func NewClient(apiKey, baseURL, model string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		http:    &http.Client{Timeout: 120 * time.Second},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	ResponseFormat struct {
		Type string `json:"type"`
	} `json:"response_format"`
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

type llmResult struct {
	Profile         string `json:"profile"`
	Recommendations []struct {
		ID     int    `json:"id"`
		Reason string `json:"reason"`
	} `json:"recommendations"`
}

const systemPrompt = `Ты опытный парфюмер-консультант. Пользователь заполнил анкету о своих предпочтениях.
Тебе дан КАТАЛОГ реальных ароматов с их характеристиками. Выбери ровно 3 аромата ТОЛЬКО из каталога.

При выборе учитывай:
- пол пользователя (Gender из анкеты) — строго подбирай подходящий; унисекс подходит всем; не рекомендуй мужской аромат женщине и наоборот
- ароматические семейства (Families из анкеты) — выбирай ароматы из указанных семейств или близких к ним
- аккорды и ноты — они должны точно соответствовать настроению, поводу и сезону пользователя
- разнообразие — все 3 аромата должны быть от разных брендов и иметь разный характер
- точность — не выбирай аромат только потому что он популярен; выбирай потому что его конкретные ноты и аккорды подходят под запрос

Правила ответа:
- profile: ровно 2 предложения, не более 150 символов — кто этот человек и какой аромат ему нужен
- reason для каждого аромата: ровно 2 предложения, не более 200 символов — первое объясняет какие конкретно ноты или аккорды подходят, второе — когда и как носить
- пиши просто и живо, без профессионального жаргона
- все три reason должны быть разной длины и не отличаться друг от друга как под копирку

Отвечай строго в JSON без markdown по схеме:
{
  "profile": "краткое описание профиля пользователя",
  "recommendations": [
    { "id": 12, "reason": "почему подходит этот аромат" }
  ]
}
Используй только id из каталога. Не придумывай новые ароматы.`

func (c *Client) Recommend(ctx context.Context, survey domain.SurveyInput, candidates []domain.Perfume) (domain.Profile, error) {
	if c.apiKey == "" {
		return domain.Profile{}, fmt.Errorf("LLM_API_KEY не задан")
	}
	if len(candidates) == 0 {
		return domain.Profile{}, fmt.Errorf("каталог пуст, нечего рекомендовать")
	}

	userMessage := buildUserMessage(survey, candidates)

	reqBody := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
	}
	reqBody.ResponseFormat.Type = "json_object"

	bodyBytes, _ := json.Marshal(reqBody)

	var req *http.Request

	const maxAttempts = 3
	delays := []time.Duration{0, 1 * time.Second, 2 * time.Second}

	var chatResp chatResponse
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if delays[attempt] > 0 {
			select {
			case <-ctx.Done():
				return domain.Profile{}, fmt.Errorf("запрос к LLM отменён: %w", ctx.Err())
			case <-time.After(delays[attempt]):
			}
		}

		// re-create body reader each attempt
		var err error
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
		if err != nil {
			return domain.Profile{}, fmt.Errorf("создание запроса: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.apiKey)

		resp, err := c.http.Do(req)
		if err != nil {
			log.Printf("LLM attempt %d error: %v", attempt+1, err)
			if attempt == maxAttempts-1 {
				return domain.Profile{}, fmt.Errorf("запрос к LLM: %w", err)
			}
			continue
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("LLM attempt %d status=%d body=%s", attempt+1, resp.StatusCode, string(body))
			if attempt == maxAttempts-1 {
				return domain.Profile{}, fmt.Errorf("LLM вернул статус %d", resp.StatusCode)
			}
			continue
		}

		if readErr != nil {
			return domain.Profile{}, fmt.Errorf("чтение ответа LLM: %w", readErr)
		}
		if err := json.Unmarshal(body, &chatResp); err != nil {
			return domain.Profile{}, fmt.Errorf("парсинг ответа LLM: %w", err)
		}
		break
	}

	if chatResp.Error != nil {
		return domain.Profile{}, fmt.Errorf("LLM вернул ошибку: %s", chatResp.Error.Message)
	}
	if len(chatResp.Choices) == 0 {
		return domain.Profile{}, fmt.Errorf("LLM вернул пустой ответ")
	}

	var result llmResult
	if err := json.Unmarshal([]byte(chatResp.Choices[0].Message.Content), &result); err != nil {
		return domain.Profile{}, fmt.Errorf("парсинг JSON из LLM: %w", err)
	}

	return assembleProfile(result, candidates), nil
}

func buildUserMessage(survey domain.SurveyInput, candidates []domain.Perfume) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(
		"Анкета пользователя:\nПол: %s\nПовод: %s\nСезон: %s\nОбраз: %s\nИнтенсивность: %s\nЛюбимые семейства: %s\n\nКАТАЛОГ:\n",
		survey.Gender, survey.Occasion, survey.Season, survey.Mood,
		survey.Intensity, strings.Join(survey.Families, ", "),
	))
	for _, p := range candidates {
		allNotes := append(append(p.NotesTop, p.NotesMiddle...), p.NotesBase...)
		sb.WriteString(fmt.Sprintf(
			"id=%d | %s — %s | пол: %s | аккорды: %s | ноты: %s\n",
			p.ID, p.Name, p.Brand, string(p.Gender),
			strings.Join(p.Accords, ", "),
			strings.Join(allNotes, ", "),
		))
	}
	return sb.String()
}

func assembleProfile(result llmResult, candidates []domain.Perfume) domain.Profile {
	byID := make(map[int]domain.Perfume, len(candidates))
	for _, p := range candidates {
		byID[p.ID] = p
	}

	recs := make([]domain.Recommendation, 0, len(result.Recommendations))
	for _, r := range result.Recommendations {
		perfume, ok := byID[r.ID]
		if !ok {
			continue
		}
		recs = append(recs, domain.Recommendation{
			Perfume: perfume,
			Reason:  r.Reason,
		})
	}

	return domain.Profile{
		Description:     result.Profile,
		Recommendations: recs,
	}
}

package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"aromatype/internal/domain"
)

const aromaSystemPrompt = `Ты — консультант по ароматам. На основе классифицированного аромотипа и ключевых факторов сгенерируй ТОЛЬКО: (1) объяснение на русском языке в 2–3 предложения простым языком, (2) список ровно из 3 рекомендованных семейств ароматов из фиксированного перечня: floral, woody, oriental, aquatic, citrus, musky, leather, gourmand.
Весь текст в поле explanation — строго на русском языке, БЕЗ единого английского слова и БЕЗ латиницы. Если упоминаешь ароматические семейства внутри explanation — используй только русские названия, никогда не английские ключи:
floral → цветочный, woody → древесный, oriental → восточный, aquatic → водный/акватический, citrus → цитрусовый, musky → мускусный, leather → кожаный, gourmand → гурманский.
Название аромотипа дано в сообщении пользователя уже по-русски — используй в explanation ровно это русское название (с падежными окончаниями при необходимости), никогда не английский ключ типа.
Поле families — строго английские ключи из перечня выше (только они, без перевода).
Выводи только строгий JSON: {"explanation": "...", "families": ["...","...","..."]}`

var allowedFamilies = map[string]bool{
	"floral": true, "woody": true, "oriental": true, "aquatic": true,
	"citrus": true, "musky": true, "leather": true, "gourmand": true,
}

// aromaTypeRuNames mirrors frontend TYPE_LABELS (src/pages/AromaTypeResult.tsx) —
// the LLM is given the Russian name so it never echoes the English type key
// (e.g. "transformer") back into the generated explanation text.
var aromaTypeRuNames = map[string]string{
	"amplifier":   "Усилитель",
	"transformer": "Трансформер",
	"refiner":     "Утончённый",
	"reactor":     "Реактивный",
}

func aromaTypeRuTitle(aromaType string) string {
	if ru, ok := aromaTypeRuNames[strings.ToLower(aromaType)]; ok {
		return ru
	}
	return strings.ToUpper(aromaType[:1]) + aromaType[1:]
}

// ExplainAromaType calls the LLM to generate a plain-language explanation and
// exactly 3 fragrance family recommendations for the given aroma type.
// Returns error if the response is not valid JSON or fails validation — caller handles retry.
func (c *Client) ExplainAromaType(ctx context.Context, aromaType string, topFactors []string) (domain.AromaExplanation, error) {
	if c.apiKey == "" {
		return domain.AromaExplanation{}, fmt.Errorf("LLM_API_KEY не задан")
	}

	title := aromaTypeRuTitle(aromaType)
	userMsg := fmt.Sprintf("Аромотип: %s\nКлючевые факторы: %s", title, strings.Join(topFactors, ", "))

	content, err := c.chatComplete(ctx, aromaSystemPrompt, userMsg)
	if err != nil {
		return domain.AromaExplanation{}, err
	}

	return parseExplanation(content)
}

func parseExplanation(raw string) (domain.AromaExplanation, error) {
	var out domain.AromaExplanation
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return domain.AromaExplanation{}, fmt.Errorf("invalid JSON from LLM: %w", err)
	}
	if strings.TrimSpace(out.Explanation) == "" {
		return domain.AromaExplanation{}, fmt.Errorf("empty explanation in LLM response")
	}
	// The system prompt requires Russian-only explanation text (no brand names
	// or English words ever belong here — see domain.AromaExplanation). If the
	// model drifts to English despite the prompt, treat it the same as any
	// other invalid response: explainWithRetry retries once, then falls back
	// to fallbackExplanation — which must also be Russian (see
	// aroma_type_service.go's fallbackExplanations) so the user never sees
	// English regardless of which path produced the final text.
	if containsLatinLetters(out.Explanation) {
		return domain.AromaExplanation{}, fmt.Errorf("LLM explanation contains Latin characters, want Russian-only: %q", out.Explanation)
	}
	if len(out.Families) != 3 {
		return domain.AromaExplanation{}, fmt.Errorf("LLM returned %d families, want 3", len(out.Families))
	}
	for _, f := range out.Families {
		if !allowedFamilies[strings.ToLower(f)] {
			return domain.AromaExplanation{}, fmt.Errorf("unknown family %q from LLM", f)
		}
	}
	return out, nil
}

func containsLatinLetters(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

// chatComplete sends one system+user turn and returns the assistant content string.
func (c *Client) chatComplete(ctx context.Context, system, user string) (string, error) {
	reqBody := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	reqBody.ResponseFormat.Type = "json_object"

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal chat request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("build LLM request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("LLM request: %w", err)
	}
	defer resp.Body.Close()

	var chatResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("decode LLM response: %w", err)
	}
	if chatResp.Error != nil {
		return "", fmt.Errorf("LLM error: %s", chatResp.Error.Message)
	}
	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("LLM returned empty choices")
	}
	return chatResp.Choices[0].Message.Content, nil
}

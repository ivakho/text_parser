package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"text_parser/internal/model"
	"text_parser/internal/prompt"

	"github.com/openai/openai-go/v3"
)

// extractJSONArray ищет в строке первый JSON-массив (ограниченный квадратными скобками).
// Если массив не найден, пытается найти отдельные JSON-объекты и обернуть их в массив.
// Возвращает подстроку, содержащую JSON-массив, или пустую строку, если ничего не найдено.
func extractJSONArray(s string) string {
	re := regexp.MustCompile(`(?s)\[.*\]`)
	match := re.FindString(s)
	if match != "" {
		return match
	}
	reObj := regexp.MustCompile(`\{[^}]+\}`)
	objects := reObj.FindAllString(s, -1)
	if len(objects) > 0 {
		return "[" + strings.Join(objects, ",") + "]"
	}
	return ""
}

// parseFlatString обрабатывает случай, когда внутри массива оказалась плоская строка (например, "milk 2").
// Используется как запасной вариант.
func parseFlatString(s string) model.Item {
	parts := strings.Fields(s)
	item := model.Item{Name: "unknown", Quantity: "unknown", Price: "unknown"}
	if len(parts) > 0 {
		item.Name = parts[0]
	}
	if len(parts) > 1 {
		item.Quantity = parts[1]
	}
	if len(parts) > 2 && parts[2] == "price" && len(parts) > 3 {
		item.Price = parts[3]
	}
	return item
}

// convertMapToItem преобразует map в структуру Item, заполняя неизвестные поля значением "unknown".
func convertMapToItem(m map[string]interface{}) model.Item {
	item := model.Item{
		Name:     "unknown",
		Quantity: "unknown",
		Price:    "unknown",
	}

	if v, ok := m["name"].(string); ok {
		item.Name = v
	}
	if v, ok := m["quantity"].(string); ok {
		item.Quantity = v
	} else if v, ok := m["quantity"].(float64); ok {
		item.Quantity = fmt.Sprintf("%.0f", v)
	}
	if v, ok := m["price"].(string); ok {
		item.Price = v
	} else if v, ok := m["price"].(float64); ok {
		item.Price = fmt.Sprintf("%.0f", v)
	}
	return item
}

// parseLLMOutput принимает сырой ответ от модели и пытается извлечь из него список Item.
// Поддерживает различные форматы, включая массив строк с JSON-объектами.
func parseLLMOutput(raw string) ([]model.Item, error) {
	jsonPart := extractJSONArray(raw)
	if jsonPart == "" {
		return nil, fmt.Errorf("no JSON array found in response")
	}

	var topLevel []interface{}
	if err := json.Unmarshal([]byte(jsonPart), &topLevel); err != nil {
		var stringArray []string
		if err2 := json.Unmarshal([]byte(jsonPart), &stringArray); err2 == nil {
			for _, s := range stringArray {
				var obj map[string]interface{}
				if err3 := json.Unmarshal([]byte(s), &obj); err3 == nil {
					topLevel = append(topLevel, obj)
				} else {
					topLevel = append(topLevel, parseFlatString(s))
				}
			}
		} else {
			return nil, fmt.Errorf("failed to parse top level JSON: %v", err)
		}
	}

	items := make([]model.Item, 0, len(topLevel))
	for _, elem := range topLevel {
		switch v := elem.(type) {
		case map[string]interface{}:
			items = append(items, convertMapToItem(v))
		case string:
			var obj map[string]interface{}
			if err := json.Unmarshal([]byte(v), &obj); err == nil {
				items = append(items, convertMapToItem(obj))
			} else {
				items = append(items, parseFlatString(v))
			}
		default:
			items = append(items, model.Item{Name: "unknown", Quantity: "unknown", Price: "unknown"})
		}
	}

	return items, nil
}

// ParseText отправляет запрос к модели и возвращает распарсенные элементы и сырой ответ.
func ParseText(ctx context.Context, client *openai.Client, input string) ([]model.Item, string, error) {
	resp, err := client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Model: "llama-3.1-8b-instant",
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage(prompt.SystemPrompt()),
				openai.UserMessage(prompt.UserPrompt(input)),
			},
		},
	)
	if err != nil {
		return nil, "", err
	}

	if len(resp.Choices) == 0 {
		return nil, "", fmt.Errorf("no choices in response")
	}

	result := resp.Choices[0].Message.Content

	items, err := parseLLMOutput(result)
	if err != nil {
		return nil, result, err
	}
	return items, result, nil
}

// ParseTextWithRetry выполняет несколько попыток парсинга с повторным запросом при ошибке.
// maxRetries определяет количество попыток.
func ParseTextWithRetry(ctx context.Context, client *openai.Client, input string, maxRetries int) ([]model.Item, string, error) {
	var lastErr error
	var lastRaw string
	for i := 0; i < maxRetries; i++ {
		items, raw, err := ParseText(ctx, client, input)
		if err == nil {
			return items, raw, nil
		}
		lastErr = err
		lastRaw = raw
	}
	return nil, lastRaw, fmt.Errorf("after %d retries: %w", maxRetries, lastErr)
}

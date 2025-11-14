package llm

import (
	"context"
	"fmt"
	"os"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

type Client struct {
	api *openai.Client
}

func NewClient() *Client {
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		fmt.Println("WARNING: OPENAI_API_KEY is empty")
	}

	return &Client{
		api: openai.NewClient(key),
	}
}

func (c *Client) Decide(goal, dom, history string) (string, error) {
	if c.api == nil {
		return "", fmt.Errorf("llm client not initialized")
	}

	systemMsg := `
Ты — агент, который управляет браузером через JSON-команды.
Всегда возвращай ОДИН JSON-объект.
Недопустимы комментарии, текст вокруг, или markdown-форматирование.

Допустимые действия:
navigate, click, input, click-and-wait, note, done.

Формат ответа:
{"action":"navigate","target":"https://site.com","value":""}
`

	userMsg := "Цель:\n" + goal + "\n\nDOM:\n" + dom + "\n\nИстория:\n" + history

	resp, err := c.api.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4o-mini",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemMsg,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: userMsg,
				},
			},
			Temperature: 0.2,
		},
	)
	if err != nil {
		return "", err
	}

	out := resp.Choices[0].Message.Content
	out = strings.TrimSpace(out)

	return out, nil
}

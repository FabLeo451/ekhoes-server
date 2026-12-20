package ai

import (
	"context"

	"google.golang.org/genai"
)

func NewClient(apiKey string) (*genai.Client, error) {
	return genai.NewClient(
		context.Background(),
		&genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		},
	)
}

package ai

import (
	"context"

	"google.golang.org/genai"
)

type Service struct {
	client *genai.Client
	model  string
}

func NewService(client *genai.Client, model string) *Service {
	return &Service{
		client: client,
		model:  model,
	}
}

func (s *Service) Ask(
	ctx context.Context,
	prompt string,
) (string, error) {

	response, err := s.client.Models.GenerateContent(
		ctx,
		s.model,
		genai.Text(prompt),
		nil,
	)

	if err != nil {
		return "", err
	}

	return response.Text(), nil
}

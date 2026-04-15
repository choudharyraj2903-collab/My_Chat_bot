package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"google.golang.org/genai"
)

type AIService struct {
	client *genai.Client
	model  string
}

// Initialize AI Service
func NewAIService() *AIService {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY not set")
	}

	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	return &AIService{
		client: client,
		model:  "gemini-2.0-flash", // fast + cheap model
	}
}

// GenerateResponse generates AI response using Gemini
func (s *AIService) GenerateAIResponse(prompt string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("empty prompt")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := s.client.Models.GenerateContent(
		ctx,
		s.model,
		genai.Text(prompt),
		nil,
	)

	if err != nil {
		return "", fmt.Errorf("gemini API error: %w", err)
	}

	if resp == nil || resp.Text() == "" {
		return "", fmt.Errorf("empty response from AI")
	}

	return resp.Text(), nil
}

// GenerateAIResponse is a convenience wrapper for handlers that returns a
// string response. It will fall back to a simple canned reply if the
// Gemini API key is not configured or the request fails.
func GenerateAIResponse(prompt string) string {
	if prompt == "" {
		return ""
	}

	// If no API key is configured, return a safe placeholder reply.
	if os.Getenv("GEMINI_API_KEY") == "" {
		log.Printf("GEMINI_API_KEY not set; using placeholder AI response")
		return "I understand your message: \"" + prompt + "\". This is an automated response. The AI service integration is pending."
	}

	svc := NewAIService()
	resp, err := svc.GenerateAIResponse(prompt)
	if err != nil {
		log.Printf("AI generation error: %v; returning fallback response", err)
		return "I understand your message: \"" + prompt + "\". This is an automated response. (AI error)"
	}
	return resp
}
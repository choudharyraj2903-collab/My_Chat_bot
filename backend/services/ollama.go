package services

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}


func GenerateAIResponse(prompt string) string {
	baseURL := os.Getenv("OLLAMA_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	url := baseURL + "/api/generate"

	reqBody := OllamaRequest{
		Model:  "tinyllama", 
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf(" Failed to marshal request: %v", err)
		return ""
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	log.Println("Calling Ollama...")

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf(" Failed to call Ollama: %v", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("❌ Failed to read response: %v", err)
		return ""
	}

	log.Println(" RAW RESPONSE:", string(body))

	var result OllamaResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("❌ Failed to parse response: %v", err)
		return ""
	}

	if result.Response == "" {
		log.Println("⚠️ Empty response from Ollama")
		return ""
	}

	log.Println("AI response received")

	return result.Response
}
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Choice struct {
	Message Message `json:"message"`
}

type ChatResponse struct {
	Choices []Choice `json:"choices"`
}

func GenerateQuestionsByAi(userText string, systemPrompt string) string {
	ctx := context.Background()

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENROUTER_API_KEY not set")
	}

	url := "https://openrouter.ai/api/v1/chat/completions"

	// Prepare request
	reqBody := ChatRequest{
		Model: "deepseek/deepseek-r1-0528:free",
		Messages: []Message{
			{Role: "user", Content: userText},
			{Role: "system", Content: systemPrompt},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Fatal(err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	// Parse response
	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		log.Fatal("Failed to parse response: ", err)
	}

	if len(chatResp.Choices) > 0 {
		return chatResp.Choices[0].Message.Content
	} else {
		return "No response from model:" + string(body)
	}
}

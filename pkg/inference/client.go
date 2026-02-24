package inference

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

// Provider defines the interface for different AI providers
type Provider interface {
	GenerateContent(prompt string) (string, error)
	GenerateStream(prompt string, onChunk func(string)) error
}

type Client struct {
	provider Provider
}

type Agent struct {
	client      *Client
	parentAgent *Agent
}

// NewClient creates a new client based on the provider name
func NewClient(providerName, apiKey, model string) (*Client, error) {
	var p Provider

	switch providerName {
	case "ollama", "ollama-qwen":
		p = &OllamaProvider{
			Model:   model,
			BaseURL: "http://localhost:11434",
			HTTP:    &http.Client{Timeout: 60 * time.Second},
		}
	case "gemini":
		return nil, fmt.Errorf("gemini provider not explicitly implemented yet")
	default:
		return nil, fmt.Errorf("unsupported provider: %s", providerName)
	}

	return &Client{
		provider: p,
	}, nil
}

func NewAgent(c *Client, parentAgent *Agent) *Agent {
	return &Agent{
		client:      c,
		parentAgent: parentAgent,
	}
}

const BaseSystemPrompt = `
You are claudio, an advanced AI coding assistant.
You are currently in specific instruction mode.
Please answer the user's questions to the best of your ability.
`

func (a *Agent) GenerateContent(prompt string, onProgress func(string)) (string, error) {
	if a.client == nil || a.client.provider == nil {
		return "", fmt.Errorf("agent client or provider is not initialized")
	}

	fullPrompt := fmt.Sprintf("%s\n\nUser: %s", BaseSystemPrompt, prompt)

	if onProgress != nil {
		done := make(chan struct{})
		// Close channel when function returns to stop the ticker
		defer close(done)

		go func() {
			words := []string{
				"Extrapolating", "Deciphering", "Formulating", "Deconstructing", "Unraveling",
				"Orchestrating", "Navigating", "Synthesizing", "Illuminating", "Crafting",
			}
			
			// Initial random word
			onProgress(fmt.Sprintf("%s...", words[rand.Intn(len(words))]))

			ticker := time.NewTicker(1 * time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-done:
					return
				case <-ticker.C:
					// Update with a new random word every second
					onProgress(fmt.Sprintf("%s...", words[rand.Intn(len(words))]))
				}
			}
		}()
	}

	return a.client.provider.GenerateContent(fullPrompt)
}

func (a *Agent) GenerateStream(prompt string, onChunk func(string), onProgress func(string)) error {
	if a.client == nil || a.client.provider == nil {
		return fmt.Errorf("agent client or provider is not initialized")
	}

	fullPrompt := fmt.Sprintf("%s\n\nUser: %s", BaseSystemPrompt, prompt)

	if onProgress != nil {
		done := make(chan struct{})
		// Close channel when function returns to stop the ticker
		defer close(done)

		go func() {
			words := []string{
				"Extrapolating", "Deciphering", "Formulating", "Deconstructing", "Unraveling",
				"Orchestrating", "Navigating", "Synthesizing", "Illuminating", "Crafting",
			}
			
			// Initial random word
			onProgress(fmt.Sprintf("%s...", words[rand.Intn(len(words))]))

			ticker := time.NewTicker(1 * time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-done:
					return
				case <-ticker.C:
					// Update with a new random word every second
					onProgress(fmt.Sprintf("%s...", words[rand.Intn(len(words))]))
				}
			}
		}()
	}

	return a.client.provider.GenerateStream(fullPrompt, onChunk)
}


type OllamaProvider struct {
	Model   string
	BaseURL string
	HTTP    *http.Client
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func (p *OllamaProvider) GenerateContent(prompt string) (string, error) {
	reqBody := OllamaRequest{
		Model:  p.Model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := p.HTTP.Post(
		fmt.Sprintf("%s/api/generate", p.BaseURL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to send request to ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama API error: %s - %s", resp.Status, string(bodyBytes))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return ollamaResp.Response, nil
}

func (p *OllamaProvider) GenerateStream(prompt string, onChunk func(string)) error {
	reqBody := OllamaRequest{
		Model:  p.Model,
		Prompt: prompt,
		Stream: true,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := p.HTTP.Post(
		fmt.Sprintf("%s/api/generate", p.BaseURL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to send request to ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ollama API error: %s - %s", resp.Status, string(bodyBytes))
	}

	decoder := json.NewDecoder(resp.Body)
	for {
		var ollamaResp OllamaResponse
		if err := decoder.Decode(&ollamaResp); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("error decoding stream: %w", err)
		}
		
		if ollamaResp.Response != "" {
			onChunk(ollamaResp.Response)
		}
		
		if ollamaResp.Done {
			break
		}
	}

	return nil
}
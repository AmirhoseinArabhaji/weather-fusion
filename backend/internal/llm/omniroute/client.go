// Package omniroute implements LLMService using an OpenAI-compatible OmniRoute gateway.
package omniroute

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/amirhosein/weather-fusion/internal/llm"
)

const (
	defaultModel     = "gpt-4o-mini"
	maxResponseBytes = 1 << 20 // 1 MiB
)

// Client is the OpenAI-compatible OmniRoute implementation of llm.LLMService.
type Client struct {
	baseURL   string
	apiKey    string
	model     string
	maxTokens int
	client    *http.Client
	log       *slog.Logger
}

// New creates a new OmniRoute LLM client.
func New(baseURL, apiKey, model string, maxTokens int, log *slog.Logger) llm.LLMService {
	if model == "" {
		model = defaultModel
	}
	return &Client{
		baseURL:   baseURL,
		apiKey:    apiKey,
		model:     model,
		maxTokens: maxTokens,
		client:    &http.Client{Timeout: 20 * time.Second},
		log:       log.With("llm", "omniroute"),
	}
}

func (c *Client) ModelName() string { return c.model }

// Enabled reports whether both a base URL and API key are configured.
func (c *Client) Enabled() bool { return c.baseURL != "" && c.apiKey != "" }

func (c *Client) Summarize(ctx context.Context, req llm.SummarizeRequest) (*llm.LLMResponse, error) {
	prompt := llm.FormatSummarizePrompt(req)
	return c.generate(ctx, llm.SummarizeSystemPrompt, prompt)
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int         `json:"index"`
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type apiError struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// httpStatusError is a typed non-2xx response so retry logic never relies on
// parsing error strings.
type httpStatusError struct {
	StatusCode int
	Message    string
	RetryAfter time.Duration
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("omniroute: status %d: %s", e.StatusCode, e.Message)
}

func resolveChatURL(rawBaseURL string) string {
	base := strings.TrimRight(rawBaseURL, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/chat/completions"
	}
	return base + "/v1/chat/completions"
}

func (c *Client) generate(ctx context.Context, systemPrompt, userPrompt string) (*llm.LLMResponse, error) {
	const maxAttempts = 3
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			delay := time.Duration(attempt) * 500 * time.Millisecond
			var statusErr *httpStatusError
			if errors.As(lastErr, &statusErr) && statusErr.RetryAfter > 0 {
				if statusErr.RetryAfter > delay {
					delay = statusErr.RetryAfter
				}
				if delay > 2*time.Second {
					delay = 2 * time.Second
				}
			}
			c.log.DebugContext(ctx, "retrying llm request", "attempt", attempt, "delay_ms", delay.Milliseconds(), "error", lastErr)
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		resp, err := c.doGenerate(ctx, systemPrompt, userPrompt)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !isRetryable(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

func isRetryable(err error) bool {
	var statusErr *httpStatusError
	if !errors.As(err, &statusErr) {
		return false
	}
	return statusErr.StatusCode == http.StatusTooManyRequests || statusErr.StatusCode >= 500
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func (c *Client) doGenerate(ctx context.Context, systemPrompt, userPrompt string) (*llm.LLMResponse, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("omniroute: no base URL configured")
	}

	reqBody := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   c.maxTokens,
		Temperature: 0.4,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("omniroute: marshal request: %w", err)
	}

	reqURL := resolveChatURL(c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("omniroute: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("omniroute: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("omniroute: read response: %w", err)
	}
	if len(respBody) > maxResponseBytes {
		return nil, fmt.Errorf("omniroute: response body too large")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := string(respBody)
		var errEnvelope apiError
		if json.Unmarshal(respBody, &errEnvelope) == nil && errEnvelope.Error.Message != "" {
			msg = errEnvelope.Error.Message
		}
		return nil, &httpStatusError{
			StatusCode: resp.StatusCode,
			Message:    msg,
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		}
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("omniroute: decode response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("omniroute: empty response choices")
	}

	modelName := parsed.Model
	if modelName == "" {
		modelName = c.model
	}

	return &llm.LLMResponse{
		Content:    strings.TrimSpace(parsed.Choices[0].Message.Content),
		TokensUsed: parsed.Usage.TotalTokens,
		Model:      modelName,
	}, nil
}

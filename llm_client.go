package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type ContentBlock struct {
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	Id        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Input     any    `json:"input,omitempty"`
	ToolUseId string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

var (
	conversations = make(map[string][]Message)
	convMu        sync.Mutex
	httpClient    = &http.Client{Timeout: 120 * time.Second}
)

func getHistory(operator string) []Message {
	convMu.Lock()
	defer convMu.Unlock()
	return conversations[operator]
}

func appendMessage(operator string, msg Message) {
	convMu.Lock()
	defer convMu.Unlock()
	conversations[operator] = append(conversations[operator], msg)
	if len(conversations[operator]) > 50 {
		conversations[operator] = conversations[operator][len(conversations[operator])-50:]
	}
}

func clearHistory(operator string) {
	convMu.Lock()
	defer convMu.Unlock()
	delete(conversations, operator)
}

type ApiRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
	Tools     []ApiTool `json:"tools,omitempty"`
}

type ApiTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema any    `json:"input_schema"`
}

type ApiResponse struct {
	Id         string         `json:"id"`
	Type       string         `json:"type"`
	Role       string         `json:"role"`
	Content    []ContentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
	Error      *ApiError      `json:"error,omitempty"`
}

type ApiError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type OaiMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []OaiToolCall `json:"tool_calls,omitempty"`
	ToolCallId string        `json:"tool_call_id,omitempty"`
}

type OaiToolCall struct {
	Id       string          `json:"id"`
	Type     string          `json:"type"`
	Function OaiToolFunction `json:"function"`
}

type OaiToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type OaiTool struct {
	Type     string         `json:"type"`
	Function OaiToolFuncDef `json:"function"`
}

type OaiToolFuncDef struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

type OaiRequest struct {
	Model    string       `json:"model"`
	Messages []OaiMessage `json:"messages"`
	Tools    []OaiTool    `json:"tools,omitempty"`
}

type OaiResponse struct {
	Id      string      `json:"id"`
	Choices []OaiChoice `json:"choices"`
	Error   *OaiRespErr `json:"error,omitempty"`
}

type OaiChoice struct {
	Message      OaiMessage `json:"message"`
	FinishReason string     `json:"finish_reason"`
}

type OaiRespErr struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

func handleChat(operator string, userMessage string) {
	if ApiKey == "" {
		sendToOperator(operator, map[string]any{
			"action":  "error",
			"message": "API key not configured. Set api_key in config.yaml",
		})
		return
	}

	appendMessage(operator, Message{
		Role:    "user",
		Content: userMessage,
	})

	sendToOperator(operator, map[string]any{
		"action": "thinking",
	})

	if ApiFormat == "openai" {
		handleChatOpenAI(operator)
		return
	}

	maxIterations := 30
	for i := 0; i < maxIterations; i++ {
		resp, err := callClaudeAPI(operator)
		if err != nil {
			sendToOperator(operator, map[string]any{
				"action":  "error",
				"message": fmt.Sprintf("Error API: %s", err.Error()),
			})
			return
		}

		appendMessage(operator, Message{
			Role:    "assistant",
			Content: resp.Content,
		})

		if resp.StopReason == "end_turn" || resp.StopReason == "max_tokens" {
			text := extractText(resp.Content)
			sendToOperator(operator, map[string]any{
				"action":  "chat_response",
				"message": text,
			})
			return
		}

		if resp.StopReason == "tool_use" {
			var toolResults []ContentBlock

			for _, block := range resp.Content {
				if block.Type != "tool_use" {
					continue
				}

				sendToOperator(operator, map[string]any{
					"action":    "tool_status",
					"tool_name": block.Name,
					"tool_id":   block.Id,
					"status":    "executing",
				})

				var args map[string]any
				switch v := block.Input.(type) {
				case map[string]any:
					args = v
				default:
					raw, _ := json.Marshal(block.Input)
					json.Unmarshal(raw, &args)
				}
				if args == nil {
					args = make(map[string]any)
				}

				result, execErr := executeToolWithOperator(block.Name, args, operator)

				toolResult := ContentBlock{
					Type:      "tool_result",
					ToolUseId: block.Id,
				}

				if execErr != nil {
					toolResult.Content = fmt.Sprintf("Error: %s", execErr.Error())
					toolResult.IsError = true
				} else {
					toolResult.Content = result
				}

				toolResults = append(toolResults, toolResult)

				sendToOperator(operator, map[string]any{
					"action":    "tool_status",
					"tool_name": block.Name,
					"tool_id":   block.Id,
					"status":    "completed",
					"is_error":  execErr != nil,
				})
			}

			appendMessage(operator, Message{
				Role:    "user",
				Content: toolResults,
			})

			continue
		}

		text := extractText(resp.Content)
		if text != "" {
			sendToOperator(operator, map[string]any{
				"action":  "chat_response",
				"message": text,
			})
		}
		return
	}

	sendToOperator(operator, map[string]any{
		"action":  "error",
		"message": "Se alcanzo el limite de iteraciones del loop agentico (15).",
	})
}

func callClaudeAPI(operator string) (*ApiResponse, error) {
	history := getHistory(operator)

	reqBody := ApiRequest{
		Model:     Model,
		MaxTokens: 4096,
		System:    SystemPrompt,
		Messages:  history,
		Tools:     getClaudeTools(),
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", ApiUrl, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", ApiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		var apiErr struct {
			Error *ApiError `json:"error"`
		}
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error != nil {
			return nil, fmt.Errorf("API error (%d): %s — %s",
				resp.StatusCode, apiErr.Error.Type, apiErr.Error.Message)
		}
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(body))
	}

	var apiResp ApiResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &apiResp, nil
}

func handleChatOpenAI(operator string) {
	maxIterations := 30
	for i := 0; i < maxIterations; i++ {
		resp, err := callOpenAIAPI(operator)
		if err != nil {
			sendToOperator(operator, map[string]any{
				"action":  "error",
				"message": fmt.Sprintf("Error API: %s", err.Error()),
			})
			return
		}

		if len(resp.Choices) == 0 {
			sendToOperator(operator, map[string]any{
				"action":  "error",
				"message": "API returned no choices",
			})
			return
		}

		choice := resp.Choices[0]
		assistantMsg := choice.Message

		if len(assistantMsg.ToolCalls) > 0 {
			var blocks []ContentBlock
			if assistantMsg.Content != "" {
				blocks = append(blocks, ContentBlock{Type: "text", Text: assistantMsg.Content})
			}
			for _, tc := range assistantMsg.ToolCalls {
				var input any
				json.Unmarshal([]byte(tc.Function.Arguments), &input)
				blocks = append(blocks, ContentBlock{
					Type:  "tool_use",
					Id:    tc.Id,
					Name:  tc.Function.Name,
					Input: input,
				})
			}
			appendMessage(operator, Message{Role: "assistant", Content: blocks})
		} else {
			appendMessage(operator, Message{Role: "assistant", Content: assistantMsg.Content})
		}

		if choice.FinishReason == "stop" || choice.FinishReason == "length" {
			text := assistantMsg.Content
			if text == "" {
				text = "(empty response)"
			}
			sendToOperator(operator, map[string]any{
				"action":  "chat_response",
				"message": text,
			})
			return
		}

		if choice.FinishReason == "tool_calls" {
			var toolResults []ContentBlock

			for _, tc := range assistantMsg.ToolCalls {
				sendToOperator(operator, map[string]any{
					"action":    "tool_status",
					"tool_name": tc.Function.Name,
					"tool_id":   tc.Id,
					"status":    "executing",
				})

				var args map[string]any
				json.Unmarshal([]byte(tc.Function.Arguments), &args)
				if args == nil {
					args = make(map[string]any)
				}

				result, execErr := executeToolWithOperator(tc.Function.Name, args, operator)

				toolResult := ContentBlock{
					Type:      "tool_result",
					ToolUseId: tc.Id,
					Name:      tc.Function.Name,
				}

				if execErr != nil {
					toolResult.Content = fmt.Sprintf("Error: %s", execErr.Error())
					toolResult.IsError = true
				} else {
					toolResult.Content = result
				}

				toolResults = append(toolResults, toolResult)

				sendToOperator(operator, map[string]any{
					"action":    "tool_status",
					"tool_name": tc.Function.Name,
					"tool_id":   tc.Id,
					"status":    "completed",
					"is_error":  execErr != nil,
				})
			}

			appendMessage(operator, Message{Role: "user", Content: toolResults})
			continue
		}

		if assistantMsg.Content != "" {
			sendToOperator(operator, map[string]any{
				"action":  "chat_response",
				"message": assistantMsg.Content,
			})
		}
		return
	}

	sendToOperator(operator, map[string]any{
		"action":  "error",
		"message": "Reached agentic loop iteration limit (30).",
	})
}

func callOpenAIAPI(operator string) (*OaiResponse, error) {
	oaiMessages := convertHistoryToOAI(operator)

	reqBody := OaiRequest{
		Model:    Model,
		Messages: oaiMessages,
		Tools:    getOpenAITools(),
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", ApiUrl, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ApiKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		var oaiErr struct {
			Error *OaiRespErr `json:"error"`
		}
		if json.Unmarshal(body, &oaiErr) == nil && oaiErr.Error != nil {
			return nil, fmt.Errorf("API error (%d): %s — %s",
				resp.StatusCode, oaiErr.Error.Type, oaiErr.Error.Message)
		}
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(body))
	}

	var oaiResp OaiResponse
	if err := json.Unmarshal(body, &oaiResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &oaiResp, nil
}

func convertHistoryToOAI(operator string) []OaiMessage {
	history := getHistory(operator)

	oaiMsgs := []OaiMessage{
		{Role: "system", Content: SystemPrompt},
	}

	for _, msg := range history {
		switch content := msg.Content.(type) {
		case string:
			oaiMsgs = append(oaiMsgs, OaiMessage{
				Role:    msg.Role,
				Content: content,
			})

		case []ContentBlock:
			if msg.Role == "assistant" {
				var toolCalls []OaiToolCall
				var textParts string
				for _, block := range content {
					if block.Type == "text" && block.Text != "" {
						textParts = block.Text
					} else if block.Type == "tool_use" {
						argsJSON, _ := json.Marshal(block.Input)
						toolCalls = append(toolCalls, OaiToolCall{
							Id:   block.Id,
							Type: "function",
							Function: OaiToolFunction{
								Name:      block.Name,
								Arguments: string(argsJSON),
							},
						})
					}
				}
				oaiMsgs = append(oaiMsgs, OaiMessage{
					Role:      "assistant",
					Content:   textParts,
					ToolCalls: toolCalls,
				})

			} else if msg.Role == "user" {
				for _, block := range content {
					if block.Type == "tool_result" {
						oaiMsgs = append(oaiMsgs, OaiMessage{
							Role:       "tool",
							Content:    block.Content,
							ToolCallId: block.ToolUseId,
						})
					}
				}
			}

		case []any:
			if msg.Role == "user" {
				for _, item := range content {
					if m, ok := item.(map[string]any); ok {
						if jstr_val, _ := m["type"].(string); jstr_val == "tool_result" {
							toolUseId, _ := m["tool_use_id"].(string)
							contentStr, _ := m["content"].(string)
							oaiMsgs = append(oaiMsgs, OaiMessage{
								Role:       "tool",
								Content:    contentStr,
								ToolCallId: toolUseId,
							})
						}
					}
				}
			}
		}
	}

	return oaiMsgs
}

func extractText(content []ContentBlock) string {
	var parts []string
	for _, block := range content {
		if block.Type == "text" && block.Text != "" {
			parts = append(parts, block.Text)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += "\n" + parts[i]
	}
	return result
}

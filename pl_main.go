package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"strconv"

	adaptix "github.com/Adaptix-Framework/axc2/v2"
)

type PluginService struct{}

var (
	Ts           adaptix.Teamserver
	ModuleDir    string
	ApiKey       string
	ApiUrl       string
	Model        string
	SystemPrompt string
	ApiFormat    string // "claude" or "openai"
)

func InitPlugin(ts any, moduleDir string, serviceConfig string) adaptix.PluginService {
	Ts = ts.(adaptix.Teamserver)
	ModuleDir = moduleDir

	// defaults
	ApiKey = ""
	ApiUrl = "https://api.anthropic.com/v1/messages"
	Model = "claude-sonnet-4-20250514"
	ApiFormat = "claude"
	SystemPrompt = "You are an AI assistant integrated into the Adaptix C2 framework. You help operators manage agents, execute commands, and monitor operations. You have access to tools that interact with the teamserver. Always be concise and precise. When executing commands on agents, confirm the action with the operator. Respond in the same language the operator uses. IMPORTANT: agent_commands_available shows native agent commands. To see ALL commands including BOFs and extensions loaded via AXS scripts, also use axscripts_commands. When an operator asks what commands are available, use BOTH tools to give a complete picture."

	for _, line := range strings.Split(serviceConfig, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "api_key:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "api_key:"))
			val = strings.Trim(val, `"'`)
			if val != "" {
				ApiKey = val
			}
		}
		if strings.HasPrefix(line, "api_url:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "api_url:"))
			val = strings.Trim(val, `"'`)
			if val != "" {
				ApiUrl = val
			}
		}
		if strings.HasPrefix(line, "model:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "model:"))
			val = strings.Trim(val, `"'`)
			if val != "" {
				Model = val
			}
		}
		if strings.HasPrefix(line, "system_prompt:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "system_prompt:"))
			val = strings.Trim(val, `"'`)
			if val != "" {
				SystemPrompt = val
			}
		}
		if strings.HasPrefix(line, "api_format:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "api_format:"))
			val = strings.Trim(val, `"'`)
			if val == "openai" {
				ApiFormat = "openai"
			}
		}
	}

	if ApiKey == "" {
		fmt.Println("[LLM-Bridge] WARNING: no api_key configured — chat will not work")
		Ts.TsLogAdd(adaptix.LogStatusError, 0, "llm-bridge", "init",
			"No api_key configured in service_config")
	}

	Ts.TsLogAdd(adaptix.LogStatusSuccess, 0, "llm-bridge", "init",
		"LLM Bridge loaded — model=%s format=%s", Model, ApiFormat)

	fmt.Printf("[LLM-Bridge] Initialized — model=%s, format=%s, module_dir=%s\n", Model, ApiFormat, ModuleDir)
	return &PluginService{}
}

func (p *PluginService) Call(operator string, function string, args string) {
	switch function {

	case "chat":
		var req struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal([]byte(args), &req); err != nil || req.Message == "" {
			sendToOperator(operator, map[string]any{
				"action":  "error",
				"message": "Mensaje vacio",
			})
			return
		}
		go handleChat(operator, req.Message)

	case "clear":
		clearHistory(operator)
		sendToOperator(operator, map[string]any{
			"action":  "cleared",
			"message": "Conversation history cleared.",
		})

	case "status":
		sendToOperator(operator, map[string]any{
			"action":     "status",
			"model":      Model,
			"has_key":    ApiKey != "",
			"api_format": ApiFormat,
		})

	default:
		sendToOperator(operator, map[string]any{
			"action":  "error",
			"message": fmt.Sprintf("funcion desconocida: %s", function),
		})
	}
}

func (p *PluginService) CallRPC(operator string, function string, args string) (string, error) {
	switch function {
	case "status":
		hasKey := ApiKey != ""
		return fmt.Sprintf(`{"status":"running","model":"%s","has_key":%s}`,
			Model, strconv.FormatBool(hasKey)), nil
	default:
		return "", fmt.Errorf("unknown RPC function: %s", function)
	}
}

func sendToOperator(operator string, payload map[string]any) {
	j, _ := json.Marshal(payload)
	Ts.TsPluginServiceSendDataClient(operator, "LLM-Bridge", string(j))
}

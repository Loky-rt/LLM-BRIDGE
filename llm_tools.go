package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	adaptix "github.com/Adaptix-Framework/axc2/v2"
)

func getClaudeTools() []ApiTool {
	return []ApiTool{
		{
			Name:        "agents_list",
			Description: "List all active agents with their details (ID, hostname, username, OS, IP, process, etc.)",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "agent_info",
			Description: "Get detailed information about a specific agent by ID",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{
						"type":        "number",
						"description": "Agent ID",
					},
				},
				"required": []string{"agent_id"},
			},
		},
		{
			Name:        "agent_commands_available",
			Description: "List all available commands for a specific agent (based on its type, OS, and loaded AXS scripts)",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{
						"type":        "number",
						"description": "Agent ID",
					},
				},
				"required": []string{"agent_id"},
			},
		},
		{
			Name:        "agent_execute",
			Description: "Execute a command on an agent using the AXS cmdline syntax (e.g. 'shell whoami', 'ls /tmp', 'cat /etc/passwd'). The task is queued for the agent.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{
						"type":        "number",
						"description": "Agent ID",
					},
					"cmdline": map[string]any{
						"type":        "string",
						"description": "Command line to execute (AXS syntax, e.g. 'shell whoami')",
					},
				},
				"required": []string{"agent_id", "cmdline"},
			},
		},
		{
			Name:        "agent_console",
			Description: "Get console output (task results) for an agent. Returns the latest messages in reverse chronological order.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{
						"type":        "number",
						"description": "Agent ID",
					},
					"limit": map[string]any{
						"type":        "number",
						"description": "Max number of console entries to return (default 20)",
					},
				},
				"required": []string{"agent_id"},
			},
		},
		{
			Name:        "agent_tasks",
			Description: "List tasks for an agent (pending, running, completed)",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{
						"type":        "number",
						"description": "Agent ID",
					},
					"limit": map[string]any{
						"type":        "number",
						"description": "Max number of tasks (default 50)",
					},
				},
				"required": []string{"agent_id"},
			},
		},
		{
			Name:        "listeners_list",
			Description: "List all active listeners",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "downloads_list",
			Description: "List all file downloads from agents",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "credentials_list",
			Description: "List all harvested credentials",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "targets_list",
			Description: "List all discovered targets/hosts",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "tunnels_list",
			Description: "List all active tunnels (SOCKS, port forwards)",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "screenshots_list",
			Description: "List all captured screenshots",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "payloads_list",
			Description: "List all generated payloads in the store",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "agent_catalog",
			Description: "List all registered agent types and their associated listeners",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "listener_catalog",
			Description: "List all registered listener types with protocol info",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "axscripts_list",
			Description: "List all loaded AXS scripts (extensions, BOFs, plugins) in the teamserver",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "axscripts_commands",
			Description: "List ALL commands registered by AXS scripts across the entire teamserver (includes BOFs, extension commands, etc. — not filtered by agent)",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "chat_send",
			Description: "Send a message to the teamserver chat (visible to all operators)",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"message": map[string]any{
						"type":        "string",
						"description": "Chat message to send",
					},
				},
				"required": []string{"message"},
			},
		},
		{
			Name:        "chat_history",
			Description: "Get recent chat messages from the teamserver",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "number",
						"description": "Max messages to return (default 50)",
					},
				},
			},
		},
		{
			Name:        "logs_list",
			Description: "Get teamserver log entries",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "number",
						"description": "Max log entries (default 50)",
					},
				},
			},
		},
	}
}

func getOpenAITools() []OaiTool {
	claudeTools := getClaudeTools()
	oaiTools := make([]OaiTool, len(claudeTools))
	for i, ct := range claudeTools {
		oaiTools[i] = OaiTool{
			Type: "function",
			Function: OaiToolFuncDef{
				Name:        ct.Name,
				Description: ct.Description,
				Parameters:  ct.InputSchema,
			},
		}
	}
	return oaiTools
}

func executeToolWithOperator(name string, args map[string]any, operator string) (string, error) {
	switch name {

	case "agents_list":
		return toolAgentsList()

	case "agent_info":
		agentId, err := argInt64(args, "agent_id")
		if err != nil {
			return "", err
		}
		return toolAgentInfo(agentId)

	case "agent_commands_available":
		agentId, err := argInt64(args, "agent_id")
		if err != nil {
			return "", err
		}
		return toolAgentCommandsAvailable(agentId)

	case "agent_execute":
		agentId, err := argInt64(args, "agent_id")
		if err != nil {
			return "", err
		}
		cmdline, _ := args["cmdline"].(string)
		if cmdline == "" {
			return "", fmt.Errorf("cmdline is required")
		}
		return toolAgentExecute(agentId, cmdline, operator)

	case "agent_console":
		agentId, err := argInt64(args, "agent_id")
		if err != nil {
			return "", err
		}
		limit := argInt(args, "limit", 20)
		return toolAgentConsole(agentId, limit)

	case "agent_tasks":
		agentId, err := argInt64(args, "agent_id")
		if err != nil {
			return "", err
		}
		limit := argInt(args, "limit", 50)
		return toolAgentTasks(agentId, limit)

	case "listeners_list":
		return toolListenersList()

	case "downloads_list":
		return toolDownloadsList()

	case "credentials_list":
		return toolCredentialsList()

	case "targets_list":
		return toolTargetsList()

	case "tunnels_list":
		return toolTunnelsList()

	case "screenshots_list":
		return toolScreenshotsList()

	case "payloads_list":
		return toolPayloadsList()

	case "agent_catalog":
		return toolAgentCatalog()

	case "listener_catalog":
		return toolListenerCatalog()

	case "axscripts_list":
		return toolAxScriptsList()

	case "axscripts_commands":
		return toolAxScriptsCommands()

	case "chat_send":
		msg, _ := args["message"].(string)
		if msg == "" {
			return "", fmt.Errorf("message is required")
		}
		return toolChatSend(msg, operator)

	case "chat_history":
		limit := argInt(args, "limit", 50)
		return toolChatHistory(limit)

	case "logs_list":
		limit := argInt(args, "limit", 50)
		return toolLogsList(limit)

	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

func toolAgentsList() (string, error) {
	jsonStr, err := Ts.TsAgentList()
	if err != nil {
		return "", err
	}

	var agents []map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &agents); err != nil {
		return jsonStr, nil
	}

	if len(agents) == 0 {
		return "No active agents.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Active agents: %d\n\n", len(agents)))
	for _, a := range agents {
		id := jnum(a["a_id"])
		name := jstr(a["a_name"])
		computer := jstr(a["a_computer"])
		user := jstr(a["a_username"])
		domain := jstr(a["a_domain"])
		extIP := jstr(a["a_external_ip"])
		intIP := jstr(a["a_internal_ip"])
		osDesc := jstr(a["a_os_desc"])
		process := jstr(a["a_process"])
		pid := jstr(a["a_pid"])
		arch := jstr(a["a_arch"])
		elevated := a["a_elevated"]
		sleep := jnum(a["a_sleep"])
		listener := jstr(a["a_listener"])
		lastTick := jnum(a["a_last_tick"])

		elevStr := ""
		if b, ok := elevated.(bool); ok && b {
			elevStr = " [ELEVATED]"
		}

		lastTickStr := ""
		if lastTick > 0 {
			t := time.Unix(int64(lastTick), 0)
			ago := time.Since(t).Truncate(time.Second)
			lastTickStr = fmt.Sprintf(" (last seen %s ago)", ago)
		}

		sb.WriteString(fmt.Sprintf("─ Agent #%d [%s]%s\n", int64(id), name, elevStr))
		sb.WriteString(fmt.Sprintf("  Host:    %s\\%s@%s\n", domain, user, computer))
		sb.WriteString(fmt.Sprintf("  IP:      %s (ext) / %s (int)\n", extIP, intIP))
		sb.WriteString(fmt.Sprintf("  OS:      %s [%s]\n", osDesc, arch))
		sb.WriteString(fmt.Sprintf("  Process: %s (PID %s)\n", process, pid))
		sb.WriteString(fmt.Sprintf("  Sleep:   %ds | Listener: %s%s\n", int(sleep), listener, lastTickStr))
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

func toolAgentInfo(agentId int64) (string, error) {
	agent, ok := Ts.TsAgentGetById(agentId)
	if !ok {
		return "", fmt.Errorf("agent %d not found", agentId)
	}
	data, _ := json.MarshalIndent(agent, "", "  ")
	return string(data), nil
}

func toolAgentCommandsAvailable(agentId int64) (string, error) {
	cmdData, err := Ts.TsAxScriptCommandsForAgent(agentId)
	if err != nil {
		return "", err
	}

	var groups []map[string]any
	if err := json.Unmarshal(cmdData, &groups); err != nil {
		return string(cmdData), nil
	}

	if len(groups) == 0 {
		return "No commands available for this agent.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Commands available for agent #%d:\n\n", agentId))

	for _, g := range groups {
		groupName, _ := g["group_name"].(string)
		if groupName != "" {
			sb.WriteString(fmt.Sprintf("── %s ──\n", groupName))
		}

		cmds, ok := g["commands"]
		if !ok {
			continue
		}
		cmdList, ok := cmds.([]any)
		if !ok {
			continue
		}

		for _, c := range cmdList {
			cmd, ok := c.(map[string]any)
			if !ok {
				continue
			}
			cname := jstr(cmd["name"])
			desc := jstr(cmd["description"])
			example := jstr(cmd["example"])

			sb.WriteString(fmt.Sprintf("  %-20s %s", cname, desc))
			if example != "" {
				sb.WriteString(fmt.Sprintf("  (e.g. %s)", example))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

func toolAgentExecute(agentId int64, cmdline string, operator string) (string, error) {

	cmdline = sanitizeCmdline(cmdline)

	Ts.TsLogAdd(adaptix.LogStatusInfo, 0, "llm-bridge", "execute",
		"agent=#%d cmdline=[%s] len=%d", agentId, cmdline, len(cmdline))

	args, _, _, _, parseOk := dynamicParseArgs(agentId, cmdline)
	if !parseOk {
		return "", fmt.Errorf("command not found or failed to parse: %s", cmdline)
	}

	agentData, exists := Ts.TsAgentGetById(agentId)
	if !exists {
		return "", fmt.Errorf("agent #%d not found", agentId)
	}

	listenerData, lExists := Ts.TsListenerGet(agentData.Listener)
	if !lExists {
		return "", fmt.Errorf("listener not found for agent #%d", agentId)
	}

	hookId, handlerId, _, hErr := Ts.TsAxScriptResolveHooks(
		agentData.Name, agentId, listenerData.RegName, agentData.Os,
		cmdline, args, operator,
	)
	if hErr != nil {
		return "", fmt.Errorf("hook resolution failed: %w", hErr)
	}

	taskId, _, err := Ts.TsAgentCommandResult(agentData.Name, agentId, operator,
		hookId, handlerId, cmdline, false, args)
	if err != nil && !strings.Contains(err.Error(), "unknown command") {
		return "", fmt.Errorf("command failed: %w", err)
	}

	if taskId > 0 {
		return fmt.Sprintf("Command '%s' queued for agent #%d (task %d). Use agent_tasks to check results.", cmdline, agentId, taskId), nil
	}
	return fmt.Sprintf("Command '%s' dispatched for agent #%d. Use agent_tasks to check results.", cmdline, agentId), nil
}

type cmdArgDef struct {
	Type         string `json:"type"`
	Name         string `json:"name"`
	Required     bool   `json:"required"`
	Flag         bool   `json:"flag"`
	Mark         string `json:"mark"`
	DefaultUsed  bool   `json:"default_used"`
	DefaultValue any    `json:"default_value,omitempty"`
}

type cmdDefEntry struct {
	Name        string        `json:"name"`
	Args        []cmdArgDef   `json:"args"`
	Subcommands []cmdDefEntry `json:"subcommands"`
}

type cmdGroup struct {
	GroupName string        `json:"group_name"`
	Commands  []cmdDefEntry `json:"commands"`
}

func dynamicParseArgs(agentId int64, cmdline string) (map[string]any, string, string, string, bool) {
	tokens := tokenizeCmdline(cmdline)
	if len(tokens) == 0 {
		return nil, "", "", "", false
	}

	cmdName := tokens[0]
	restTokens := tokens[1:]

	cmdData, err := Ts.TsAxScriptCommandsForAgent(agentId)
	if err != nil {
		return nil, "", "", "", false
	}

	var groups []cmdGroup
	if err := json.Unmarshal(cmdData, &groups); err != nil {
		return nil, "", "", "", false
	}

	var matchedCmd *cmdDefEntry
	var groupName string
	for gi := range groups {
		for ci := range groups[gi].Commands {
			if groups[gi].Commands[ci].Name == cmdName {
				matchedCmd = &groups[gi].Commands[ci]
				groupName = groups[gi].GroupName
				break
			}
		}
		if matchedCmd != nil {
			break
		}
	}
	if matchedCmd == nil {
		return nil, "", "", "", false
	}

	argDefs := matchedCmd.Args
	subName := ""
	if len(matchedCmd.Subcommands) > 0 && len(restTokens) > 0 {
		for si := range matchedCmd.Subcommands {
			if matchedCmd.Subcommands[si].Name == restTokens[0] {
				subName = restTokens[0]
				argDefs = matchedCmd.Subcommands[si].Args
				restTokens = restTokens[1:]
				break
			}
		}
	}

	parsedArgsMap := make(map[string]string)

	wideKey := ""
	if len(restTokens) > 0 {
		wideKey = restTokens[0]
	}

	for i := 0; i < len(restTokens); i++ {
		tok := restTokens[i]
		isWideArgs := true

		for _, ad := range argDefs {
			if ad.Flag {
				if ad.Type == "BOOL" && ad.Mark == tok {
					parsedArgsMap[ad.Mark] = "true"
					wideKey = ad.Mark
					isWideArgs = false
					break
				} else if ad.Mark == tok && i+1 < len(restTokens) {
					i++
					parsedArgsMap[ad.Name] = restTokens[i]
					wideKey = ad.Name
					isWideArgs = false
					break
				}
			} else if _, exists := parsedArgsMap[ad.Name]; !exists {
				parsedArgsMap[ad.Name] = tok
				wideKey = ad.Name
				isWideArgs = false
				break
			}
		}

		if isWideArgs {
			var wideStr string
			for j := i; j < len(restTokens); j++ {
				wideStr += " " + restTokens[j]
			}
			parsedArgsMap[wideKey] += wideStr
			break
		}
	}

	args := make(map[string]any)
	args["command"] = cmdName
	if subName != "" {
		args["subcommand"] = subName
	}
	for _, ad := range argDefs {
		_, hasName := parsedArgsMap[ad.Name]
		_, hasMark := parsedArgsMap[ad.Mark]

		if hasName || hasMark {
			switch ad.Type {
			case "STRING":
				args[ad.Name] = parsedArgsMap[ad.Name]
			case "INT":
				args[ad.Name] = convertArgValue("INT", parsedArgsMap[ad.Name])
			case "BOOL":
				args[ad.Mark] = parsedArgsMap[ad.Mark] == "true"
			case "FILE":
				filePath := strings.TrimSpace(parsedArgsMap[ad.Name])
				fileData, fErr := os.ReadFile(filePath)
				if fErr != nil {
					Ts.TsLogAdd(adaptix.LogStatusError, 0, "llm-bridge", "parse",
						"FILE arg %s: failed to read %s: %v", ad.Name, filePath, fErr)
					args[ad.Name] = ""
					args[ad.Name+"_path"] = filePath
				} else {
					args[ad.Name] = base64.StdEncoding.EncodeToString(fileData)
					args[ad.Name+"_path"] = filePath
				}
			}
		} else if ad.Required && ad.DefaultUsed {
			switch ad.Type {
			case "STRING":
				if s, ok := ad.DefaultValue.(string); ok {
					args[ad.Name] = s
				}
			case "INT":
				args[ad.Name] = convertArgValue("INT", fmt.Sprintf("%v", ad.DefaultValue))
			case "BOOL":
				if b, ok := ad.DefaultValue.(bool); ok {
					args[ad.Mark] = b
				}
			}
		}
	}

	return args, cmdName, subName, groupName, true
}

func convertArgValue(argType string, val string) any {
	switch argType {
	case "INT":
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		return val
	case "BOOL":
		return val == "true" || val == "1"
	default:
		return val
	}
}

func tokenizeCmdline(cmdline string) []string {
	var tokens []string
	var current strings.Builder
	inQuote := rune(0)

	for _, r := range cmdline {
		switch {
		case inQuote != 0:
			if r == inQuote {
				inQuote = 0
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			inQuote = r
		case r == ' ' || r == '\t':
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

func sanitizeCmdline(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastWasSpace := false
	for _, r := range s {
		if r <= ' ' || isUnicodeSpace(r) {
			if !lastWasSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastWasSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastWasSpace = false
	}
	return strings.TrimSpace(b.String())
}

func isUnicodeSpace(r rune) bool {
	switch r {
	case 0x00A0,
		0x2000, 0x2001, 0x2002, 0x2003,
		0x2004, 0x2005, 0x2006, 0x2007,
		0x2008, 0x2009, 0x200A,
		0x200B,
		0x202F,
		0x205F,
		0x3000,
		0xFEFF:
		return true
	}
	return false
}

func toolAgentConsole(agentId int64, limit int) (string, error) {
	data, err := Ts.TsConsoleGetPage(agentId, 0, limit, "")
	if err != nil {
		return "", err
	}

	var page map[string]any
	if err := json.Unmarshal(data, &page); err != nil {
		return string(data), nil
	}

	rows, ok := page["rows"]
	if !ok {
		return "No console output.", nil
	}
	rowList, ok := rows.([]any)
	if !ok || len(rowList) == 0 {
		return "No console output.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Console output for agent #%d (%d entries):\n\n", agentId, len(rowList)))

	for _, r := range rowList {
		row, ok := r.(map[string]any)
		if !ok {
			continue
		}

		cmdline := jstr(row["t_command_line"])
		msg := jstr(row["t_message"])
		clearText := jstr(row["t_clear_text"])
		msgType := int(jnum(row["t_message_type"]))

		typeStr := "INFO"
		switch msgType {
		case adaptix.MESSAGE_ERROR:
			typeStr = "ERROR"
		case adaptix.MESSAGE_SUCCESS:
			typeStr = "SUCCESS"
		}

		if cmdline != "" {
			sb.WriteString(fmt.Sprintf("[%s] > %s\n", typeStr, cmdline))
		}
		if clearText != "" {
			sb.WriteString(clearText)
			sb.WriteString("\n")
		} else if msg != "" {
			sb.WriteString(msg)
			sb.WriteString("\n")
		}
		sb.WriteString("---\n")
	}

	return sb.String(), nil
}

func toolAgentTasks(agentId int64, limit int) (string, error) {
	data, err := Ts.TsTasksGetPage(agentId, 0, limit, "", "", "", nil)
	if err != nil {
		return "", err
	}
	return prettyJSON(data), nil
}

func toolListenersList() (string, error) {
	jsonStr, err := Ts.TsListenerList()
	if err != nil {
		return "", err
	}

	var listeners []map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &listeners); err != nil {
		return jsonStr, nil
	}

	if len(listeners) == 0 {
		return "No active listeners.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Listeners: %d\n\n", len(listeners)))
	for _, l := range listeners {
		name := jstr(l["l_name"])
		proto := jstr(l["l_protocol"])
		ltype := jstr(l["l_type"])
		bindHost := jstr(l["l_bind_host"])
		bindPort := jstr(l["l_bind_port"])
		agentAddr := jstr(l["l_agent_addr"])
		status := jstr(l["l_status"])

		sb.WriteString(fmt.Sprintf("─ %s [%s/%s] status=%s\n", name, proto, ltype, status))
		sb.WriteString(fmt.Sprintf("  Bind: %s:%s | Agent addr: %s\n\n", bindHost, bindPort, agentAddr))
	}

	return sb.String(), nil
}

func toolDownloadsList() (string, error) {
	jsonStr, err := Ts.TsDownloadList()
	if err != nil {
		return "", err
	}
	return formatList(jsonStr, "downloads")
}

func toolCredentialsList() (string, error) {
	jsonStr, err := Ts.TsCredentilsList()
	if err != nil {
		return "", err
	}
	return formatList(jsonStr, "credentials")
}

func toolTargetsList() (string, error) {
	jsonStr, err := Ts.TsTargetsList()
	if err != nil {
		return "", err
	}
	return formatList(jsonStr, "targets")
}

func toolTunnelsList() (string, error) {
	jsonStr, err := Ts.TsTunnelList()
	if err != nil {
		return "", err
	}
	return formatList(jsonStr, "tunnels")
}

func toolScreenshotsList() (string, error) {
	jsonStr, err := Ts.TsScreenshotList()
	if err != nil {
		return "", err
	}
	return formatList(jsonStr, "screenshots")
}

func toolPayloadsList() (string, error) {
	data, err := Ts.TsPayloadList(false)
	if err != nil {
		return "", err
	}
	return formatList(string(data), "payloads")
}

func toolAgentCatalog() (string, error) {
	jsonStr, err := Ts.TsAgentCatalog()
	if err != nil {
		return "", err
	}
	return prettyJSON([]byte(jsonStr)), nil
}

func toolListenerCatalog() (string, error) {
	jsonStr, err := Ts.TsListenerCatalog()
	if err != nil {
		return "", err
	}
	return prettyJSON([]byte(jsonStr)), nil
}

func toolAxScriptsList() (string, error) {
	result, err := Ts.TsAxScriptList()
	if err != nil {
		return "", fmt.Errorf("failed to list AXS scripts: %v", err)
	}
	if result == "" {
		return "No AXS scripts loaded.", nil
	}
	return result, nil
}

func toolAxScriptsCommands() (string, error) {
	result, err := Ts.TsAxScriptCommands()
	if err != nil {
		return "", fmt.Errorf("failed to list AXS script commands: %v", err)
	}
	if result == "" {
		return "No commands registered by AXS scripts.", nil
	}
	return result, nil
}

func toolChatSend(message string, operator string) (string, error) {
	Ts.TsChatSendMessage(operator, message, 0, "")
	return "Message sent to teamserver chat.", nil
}

func toolChatHistory(limit int) (string, error) {
	data := Ts.TsChatHistory(limit, 0)
	if data == nil {
		return "No chat messages.", nil
	}
	return prettyJSON(data), nil
}

func toolLogsList(limit int) (string, error) {
	data, err := Ts.TsLogsGetPage(0, limit)
	if err != nil {
		return "", err
	}
	return prettyJSON(data), nil
}

func argInt64(args map[string]any, key string) (int64, error) {
	v, ok := args[key]
	if !ok {
		return 0, fmt.Errorf("%s is required", key)
	}
	switch val := v.(type) {
	case float64:
		return int64(val), nil
	case json.Number:
		return val.Int64()
	case string:
		return strconv.ParseInt(val, 10, 64)
	default:
		return 0, fmt.Errorf("%s: invalid type", key)
	}
}

func argInt(args map[string]any, key string, def int) int {
	v, ok := args[key]
	if !ok {
		return def
	}
	switch val := v.(type) {
	case float64:
		return int(val)
	case json.Number:
		n, _ := val.Int64()
		return int(n)
	default:
		return def
	}
}

func jstr(v any) string {
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func jnum(v any) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case json.Number:
		f, _ := val.Float64()
		return f
	default:
		return 0
	}
}

func prettyJSON(data []byte) string {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data)
	}
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(data)
	}
	return string(pretty)
}

func formatList(jsonStr string, label string) (string, error) {
	var items []any
	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return jsonStr, nil
	}
	if len(items) == 0 {
		return fmt.Sprintf("No %s found.", label), nil
	}
	pretty, _ := json.MarshalIndent(items, "", "  ")
	title := strings.ToUpper(label[:1]) + label[1:]
	return fmt.Sprintf("%s (%d):\n%s", title, len(items), string(pretty)), nil
}

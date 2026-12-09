# LLM-BRIDGE

AI chat assistant integrated into Adaptix C2. Lets operators interact with agents, execute commands, and monitor operations through natural language — powered by tool use.

Supports any LLM provider with a Claude or OpenAI-compatible API.

## Supported Providers

| Provider | API Format | Example Model |
|----------|-----------|---------------|
| Claude (Anthropic) | `claude` | `claude-opus-4-6` |
| OpenAI | `openai` | `gpt-4o` |
| DeepSeek | `openai` | `deepseek-flash` |
| Groq | `openai` | `llama-3.3-70b-versatile` |
| Ollama (local) | `openai` | `llama3.1` |

Any provider that implements the OpenAI chat completions API works with `api_format: "openai"`.

## Installation

### Method 1: Clone and install

```bash
git clone https://github.com/Loky-rt/LLM-BRIDGE.git
cd /path/to/Adaptix
./dist/axtool adaptix.spec ext install /path/to/LLM-BRIDGE
```

### Method 2: Install directly from URL

```bash
cd /path/to/Adaptix
./dist/axtool adaptix.spec ext install https://github.com/Loky-rt/LLM-BRIDGE
```

## Configuration

Edit `config.yaml` before installing. The only required field is `api_key`.

```yaml
service_config: |
  api_key: "YOUR_API_KEY"
  model: "claude-opus-4-6"
  api_url: "https://api.anthropic.com/v1/messages"
  api_format: "claude"
```

### Configuration Fields

| Field | Required | Description |
|-------|----------|-------------|
| `api_key` | Yes | API key for your provider |
| `model` | No | Model name (default: `claude-sonnet-4-20250514`) |
| `api_url` | No | API endpoint URL (default: Anthropic) |
| `api_format` | No | `claude` or `openai` (default: `claude`) |

### Provider Examples

**Claude (Anthropic)**
```yaml
api_key: "sk-ant-..."
model: "claude-opus-4-6"
api_url: "https://api.anthropic.com/v1/messages"
api_format: "claude"
```

**OpenAI**
```yaml
api_key: "sk-..."
model: "gpt-4o"
api_url: "https://api.openai.com/v1/chat/completions"
api_format: "openai"
```

**DeepSeek**
```yaml
api_key: "sk-..."
model: "deepseek-flash"
api_url: "https://api.deepseek.com/chat/completions"
api_format: "openai"
```

**Groq**
```yaml
api_key: "gsk_..."
model: "llama-3.3-70b-versatile"
api_url: "https://api.groq.com/openai/v1/chat/completions"
api_format: "openai"
```

**Ollama (local)**
```yaml
api_key: "ollama"
model: "llama3.1"
api_url: "http://localhost:11434/v1/chat/completions"
api_format: "openai"
```

## Available Tools

Once active, the AI assistant has access to the following teamserver tools:

| Tool | Description |
|------|-------------|
| `agents_list` | List all active agents |
| `agent_info` | Get details of a specific agent |
| `agent_commands_available` | List commands available for an agent |
| `agent_execute` | Execute a command on an agent |
| `agent_console` | Read console output from an agent |
| `agent_tasks` | List tasks for an agent |
| `listeners_list` | List active listeners |
| `downloads_list` | List file downloads |
| `credentials_list` | List harvested credentials |
| `targets_list` | List discovered targets |
| `tunnels_list` | List active tunnels |
| `screenshots_list` | List captured screenshots |
| `payloads_list` | List generated payloads |
| `agent_catalog` | List registered agent types |
| `listener_catalog` | List registered listener types |
| `axscripts_list` | List loaded AXS scripts |
| `axscripts_commands` | List all AXS script commands |
| `chat_send` | Send a message to teamserver chat |
| `chat_history` | Get chat history |
| `logs_list` | Get teamserver logs |

## Usage

After installation, the LLM-Bridge panel appears as a dock in the Adaptix client. Type messages in the input field to interact with the AI assistant. The assistant can query agents, execute commands, and retrieve information from the teamserver on your behalf.

- **Send**: Type a message and press Send or hit Enter
- **Clear**: Clears the conversation history
- **Status indicator**: Shows connection and model status

The assistant responds in the same language you use.

## Build Requirements

- Go 1.26+
- Adaptix Framework v2.0+


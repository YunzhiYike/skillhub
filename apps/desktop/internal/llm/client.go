package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"skillhub/contract"
)

// ConfigInput belongs to the desktop boundary, never the shared contract or DB.
type ConfigInput struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
	ClearKey bool   `json:"clearKey"`
}

func Defaults() []contract.AIConfig {
	return []contract.AIConfig{
		{Provider: "openai", Name: "GPT / OpenAI", BaseURL: "https://api.openai.com/v1", Model: "gpt-4.1-mini"},
		{Provider: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com", Model: "deepseek-flash"},
		{Provider: "gemini", Name: "Gemini", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", Model: "gemini-4-hydrogen"},
	}
}

func Validate(c contract.AIConfig) (contract.AIConfig, error) {
	found := false
	for _, d := range Defaults() {
		if d.Provider == c.Provider {
			c.Name, found = d.Name, true
			break
		}
	}
	if !found {
		return c, errors.New("不支持的 AI 服务")
	}
	c.BaseURL = strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(c.BaseURL), "/"), "/chat/completions")
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(c.BaseURL) > 2048 {
		return c, errors.New("请输入有效的 AI API 基础地址，不含密钥或查询参数")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return c, errors.New("AI 服务地址须使用 HTTP 或 HTTPS")
	}
	c.Model = strings.TrimSpace(c.Model)
	if c.Model == "" || len(c.Model) > 200 || strings.ContainsAny(c.Model, "\r\n") {
		return c, errors.New("请填写有效的模型名称")
	}
	c.HasKey = false
	return c, nil
}

// All three providers expose an OpenAI-compatible Chat Completions endpoint.
// Redirects are rejected so an API key is never forwarded to another endpoint.
func Complete(ctx context.Context, c contract.AIConfig, key, system, text string) (string, error) {
	out, err := Chat(ctx, c, key, []Message{{Role: "system", Content: system}, {Role: "user", Content: text}}, nil, "")
	if err != nil {
		return "", err
	}
	if out.FinishReason != "stop" || len(out.Message.ToolCalls) > 0 {
		return "", errors.New("AI 输出未完整完成，请缩小范围或更换模型后重试")
	}
	if strings.TrimSpace(out.Message.Content) == "" {
		return "", errors.New("AI 未返回可用的优化内容")
	}
	return out.Message.Content, nil
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type ToolCall struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	Function     FunctionCall    `json:"function"`
	ExtraContent json.RawMessage `json:"extra_content,omitempty"`
}
type Message struct {
	Role             string     `json:"role"`
	Content          string     `json:"content"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string     `json:"tool_call_id,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
	Refusal          string     `json:"refusal,omitempty"`
}
type FunctionDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}
type ToolDefinition struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}
type ChatResult struct {
	Message          Message
	FinishReason     string
	PromptTokens     int
	CompletionTokens int
}

// Chat is the shared provider adapter; tools execute locally through the MCP host.
func Chat(ctx context.Context, c contract.AIConfig, key string, messages []Message, tools []ToolDefinition, toolChoice string) (ChatResult, error) {
	var empty ChatResult
	var err error
	c, err = Validate(c)
	if err != nil {
		return empty, err
	}
	if strings.TrimSpace(key) == "" {
		return empty, errors.New("请先在 AI 配置中保存 API Key")
	}
	request := map[string]any{
		"model": c.Model, "stream": false,
		"messages": messages,
	}
	if len(tools) > 0 {
		request["tools"] = tools
		request["tool_choice"] = toolChoice
	}
	body, err := json.Marshal(request)
	if err != nil {
		return empty, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return empty, errors.New("AI 请求地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	client := &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return empty, ctx.Err()
		}
		return empty, errors.New("无法连接 AI 服务或请求超时，请检查网络与服务地址")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		hint := "请检查模型、服务地址后重试"
		switch res.StatusCode {
		case 400:
			if len(tools) > 0 {
				hint = "请检查模型与中转接口是否支持 tools / function calling；不会退回整批发送代码"
			}
		case 401, 403:
			hint = "请检查 API Key 和模型访问权限"
		case 429:
			hint = "请求受限或额度不足，请稍后重试"
		case 500, 502, 503, 504:
			hint = "AI 服务暂时不可用，请稍后重试"
		}
		// Do not persist untrusted error bodies that may echo credentials or text.
		return empty, fmt.Errorf("AI 请求失败（HTTP %d）：%s", res.StatusCode, hint)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if err != nil {
		return empty, errors.New("读取 AI 响应失败")
	}
	if len(b) > 4<<20 {
		return empty, errors.New("AI 响应过大，请缩小优化范围")
	}
	var out struct {
		Choices []struct {
			FinishReason string  `json:"finish_reason"`
			Message      Message `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(b, &out) != nil || len(out.Choices) == 0 {
		return empty, errors.New("AI 服务返回了无效响应")
	}
	choice := out.Choices[0]
	if choice.Message.Refusal != "" {
		return empty, errors.New("AI 未返回可用的优化内容")
	}
	return ChatResult{Message: choice.Message, FinishReason: choice.FinishReason, PromptTokens: out.Usage.PromptTokens, CompletionTokens: out.Usage.CompletionTokens}, nil
}

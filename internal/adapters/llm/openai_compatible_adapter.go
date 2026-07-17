package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"video2md/pkg/config"
)

type OpenAICompatible struct {
	cfg config.Config
}

func NewOpenAICompatible(cfg config.Config) *OpenAICompatible {
	return &OpenAICompatible{cfg: cfg}
}

func (a *OpenAICompatible) Optimize(ctx context.Context, req Request) (Result, error) {
	if strings.TrimSpace(a.cfg.LLM.APIKey) == "" || strings.TrimSpace(a.cfg.LLM.BaseURL) == "" || strings.TrimSpace(a.cfg.LLM.Model) == "" {
		return Result{}, fmt.Errorf("LLM config is incomplete")
	}
	raw, err := os.ReadFile(req.TranscriptPath)
	if err != nil {
		return Result{}, err
	}
	transcript := strings.TrimSpace(string(raw))
	if transcript == "" {
		return Result{}, fmt.Errorf("transcript is empty")
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return Result{}, err
	}

	payload := chatCompletionRequest{
		Model: a.cfg.LLM.Model,
		Messages: []message{
			{Role: "system", Content: "你是专业且严谨的语音转写文本整理助手，核心准则：内容绝对保真，仅做格式优化与识别纠错，绝不篡改、增删原文任何核心信息。"},
			{Role: "user", Content: buildPrompt(transcript)},
		},
		Temperature: 0.3,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.cfg.LLM.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+a.cfg.LLM.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: time.Duration(a.cfg.LLM.TimeoutSeconds) * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("LLM API status %d", resp.StatusCode)
	}

	var decoded chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return Result{}, err
	}
	if len(decoded.Choices) == 0 {
		return Result{}, fmt.Errorf("LLM response has no choices")
	}
	result := strings.TrimSpace(decoded.Choices[0].Message.Content)
	if result == "" {
		return Result{}, fmt.Errorf("LLM response is empty")
	}
	if err := os.WriteFile(req.OutputPath, []byte(result), 0o644); err != nil {
		return Result{}, err
	}
	return Result{MarkdownPath: req.OutputPath}, nil
}

func buildPrompt(rawText string) string {
	return fmt.Sprintf(`请对下面的语音转写文本进行优化处理，严格遵循以下所有要求：
### 一、内容处理红线（必须严格遵守）
1.  **核心内容零修改**：原文的所有核心观点、关键数据、具体案例、结论判断必须完整保留，不得增删、改写、润色核心信息，不得加入你自己的观点或补充任何外部信息。
2.  **口语精简不丢信息**：可删除纯口语化的冗余铺垫、无意义的过渡语气词，但承载有效信息的口语表述仅需转为书面语，不得删除任何信息点。

### 二、输出格式要求（标准 Markdown）
1.  **开头分类标签**：全文第一行单独放置，格式为：**分类标签：一级分类/二级分类**
    参考一级分类方向（包括但不限于）：科技工具、财经理财、日常生活、成长感悟、知识科普、职场发展、娱乐评论、教育学习、时事资讯；二级分类为对应领域的细分方向。
2.  **正文结构化梳理**：
    - 自动梳理原文逻辑，设置 1 个一级标题（文档核心主题）、多个二级标题划分大章节，内容层级丰富的可补充三级标题。
    - 正文按语义逻辑拆分段落，段落之间空行分隔，提升可读性。
    - 列举类、分点类内容可使用无序列表呈现，不改变原文表述。
3.  **结尾内容总结**：全文最后，以 `+"`## 内容总结`"+` 作为二级标题单独占行，另起段落撰写全文总结，精准概括原文核心观点、关键数据与核心结论，不得引入原文外的信息。
4.  最终只输出纯 Markdown 文本，不要包裹 `+"```markdown"+` 代码块，不要添加任何额外的解释、说明、前缀后缀。

以下是待处理的转写文本：
---
%s
---

请直接输出处理后的完整 Markdown 内容，不要添加任何额外解释、说明或前缀后缀。`, rawText)
}

type chatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

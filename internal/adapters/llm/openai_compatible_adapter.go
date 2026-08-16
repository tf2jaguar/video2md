package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"

	"video2md/pkg/config"
	"video2md/pkg/logger"
)

const llmRetryCount = 6

var llmRetryBackoffs = []time.Duration{
	time.Second,
	2 * time.Second,
	4 * time.Second,
	8 * time.Second,
	16 * time.Second,
	32 * time.Second,
}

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

	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  a.cfg.LLM.APIKey,
		BaseURL: a.cfg.LLM.BaseURL,
		Model:   a.cfg.LLM.Model,
		Timeout: time.Duration(a.cfg.LLM.TimeoutSeconds) * time.Second,
	})
	if err != nil {
		return Result{}, fmt.Errorf("create chat model: %w", err)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是专业且严谨的语音转写文本整理助手，核心准则：内容绝对保真，仅做格式优化与识别纠错，绝不篡改、增删原文任何核心信息。"),
		schema.UserMessage(buildPrompt(transcript)),
	}

	resp, err := generateWithRetry(ctx, func(ctx context.Context) (*schema.Message, error) {
		return model.Generate(ctx, messages)
	}, sleepWithContext)
	if err != nil {
		return Result{}, err
	}

	content := strings.TrimSpace(resp.Content)
	if content == "" {
		return Result{}, fmt.Errorf("LLM response is empty")
	}
	if err := os.WriteFile(req.OutputPath, []byte(content), 0o644); err != nil {
		return Result{}, err
	}
	result := Result{MarkdownPath: req.OutputPath}
	if resp.ResponseMeta != nil && resp.ResponseMeta.Usage != nil {
		result.PromptTokens = resp.ResponseMeta.Usage.PromptTokens
		result.CompletionTokens = resp.ResponseMeta.Usage.CompletionTokens
		result.TotalTokens = resp.ResponseMeta.Usage.TotalTokens
	}
	return result, nil
}

type generateFunc func(context.Context) (*schema.Message, error)
type sleepFunc func(context.Context, time.Duration) error

func generateWithRetry(ctx context.Context, generate generateFunc, sleep sleepFunc) (*schema.Message, error) {
	log := logger.FromContext(ctx)
	var lastErr error
	for attempt := 1; attempt <= llmRetryCount+1; attempt++ {
		resp, err := generate(ctx)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !isRetryableLLMStatus(err) || attempt > llmRetryCount {
			return nil, err
		}
		delay := llmRetryBackoffs[attempt-1]
		log.Warn("llm call failed, retrying with exponential backoff", map[string]any{
			"attempt":     attempt,
			"retry":       attempt,
			"max_retries": llmRetryCount,
			"delay_ms":    delay.Milliseconds(),
			"status":      llmHTTPStatus(err),
			"error":       err.Error(),
		})
		if err := sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableLLMStatus(err error) bool {
	status := llmHTTPStatus(err)
	return status == http.StatusTooManyRequests || (status >= http.StatusInternalServerError && status < 600)
}

func llmHTTPStatus(err error) int {
	var apiErr *openai.APIError
	if errors.As(err, &apiErr) {
		return apiErr.HTTPStatusCode
	}
	return 0
}

func buildPrompt(rawText string) string {
	b := new(strings.Builder)
	b.WriteString("请对下面的语音转写文本进行优化处理，严格遵循以下所有要求：\n")
	b.WriteString("### 一、内容处理红线（必须严格遵守）\n")
	b.WriteString("1.  **核心内容零修改**：原文的所有核心观点、关键数据、具体案例、结论判断必须完整保留，不得增删、改写、润色核心信息，不得加入你自己的观点或补充任何外部信息。\n")
	b.WriteString("2.  **口语精简不丢信息**：可删除纯口语化的冗余铺垫、无意义的过渡语气词，但承载有效信息的口语表述仅需转为书面语，不得删除任何信息点。\n\n")
	b.WriteString("### 二、输出格式要求（标准 Markdown）\n")
	b.WriteString("1.  **开头分类标签**：全文第一行单独放置，格式为：**分类标签：一级分类/二级分类**\n")
	b.WriteString("    参考一级分类方向（包括但不限于）：科技工具、财经理财、日常生活、成长感悟、知识科普、职场发展、娱乐评论、教育学习、时事资讯；二级分类为对应领域的细分方向。\n")
	b.WriteString("2.  **正文结构化梳理**：\n")
	b.WriteString("    - 自动梳理原文逻辑，设置 1 个一级标题（文档核心主题）、多个二级标题划分大章节，内容层级丰富的可补充三级标题。\n")
	b.WriteString("    - 正文按语义逻辑拆分段落，段落之间空行分隔，提升可读性。\n")
	b.WriteString("    - 列举类、分点类内容可使用无序列表呈现，不改变原文表述。\n")
	b.WriteString("3.  **结尾内容总结**：全文最后，以 `## 内容总结` 作为二级标题单独占行，另起段落撰写全文总结，精准概括原文核心观点、关键数据与核心结论，不得引入原文外的信息。\n")
	b.WriteString("4.  最终只输出纯 Markdown 文本，不要包裹 ```markdown 代码块，不要添加任何额外的解释、说明、前缀后缀。\n\n")
	b.WriteString("以下是待处理的转写文本：\n---\n")
	b.WriteString(rawText)
	b.WriteString("\n---\n\n请直接输出处理后的完整 Markdown 内容，不要添加任何额外解释、说明或前缀后缀。")
	return b.String()
}

package graphviz

import (
	"fmt"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/graph/subgraphs"
)

// NodeStyle defines display properties for a node.
type NodeStyle struct {
	Label    string
	Shape    string // rectangle, oval, hexagon
	Subgraph string // subgraph name if this node is part of a subgraph
}

var mainNodeStyles = map[string]NodeStyle{
	graph.NodeInputParser:  {Label: "输入解析与平台识别", Shape: "rectangle"},
	graph.NodeEnvInit:      {Label: "环境初始化", Shape: "rectangle"},
	graph.NodeAudioFetch:   {Label: "音频获取子图", Shape: "hexagon"},
	graph.NodeASR:          {Label: "ASR 语音转写", Shape: "rectangle"},
	graph.NodeLLMOptimize:  {Label: "LLM 语义优化", Shape: "rectangle"},
	graph.NodeResultOutput: {Label: "结果输出", Shape: "rectangle"},
	composeSTART:           {Label: "START", Shape: "oval"},
	composeEND:             {Label: "END", Shape: "oval"},
}

var audioSubNodeStyles = map[string]NodeStyle{
	subgraphs.NodeAudioCacheCheck:   {Label: "音频缓存校验", Shape: "rectangle"},
	subgraphs.NodeReadCacheMetadata: {Label: "读取缓存元数据", Shape: "rectangle"},
	subgraphs.NodePlatformRoute:     {Label: "平台适配器路由", Shape: "rectangle"},
	subgraphs.NodeDirectAudio:       {Label: "模式1: 直接提取音频", Shape: "rectangle"},
	subgraphs.NodeFallbackVideo:     {Label: "模式2: 下载完整视频", Shape: "rectangle"},
	subgraphs.NodeFormatAudio:       {Label: "统一转MP3格式", Shape: "rectangle"},
	subgraphs.NodeExtractMetadata:   {Label: "提取视频元数据", Shape: "rectangle"},
}

const composeSTART = "start"
const composeEND = "end"

// MainGraphMermaid returns a Mermaid flowchart definition for the main workflow DAG.
func MainGraphMermaid() string {
	var b strings.Builder
	b.WriteString("```mermaid\n")
	b.WriteString("graph TD\n")
	b.WriteString("    %% 主工作流 DAG\n")
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeInputParser, mainNodeStyles[graph.NodeInputParser].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeEnvInit, mainNodeStyles[graph.NodeEnvInit].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeAudioFetch, mainNodeStyles[graph.NodeAudioFetch].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeASR, mainNodeStyles[graph.NodeASR].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeLLMOptimize, mainNodeStyles[graph.NodeLLMOptimize].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", graph.NodeResultOutput, mainNodeStyles[graph.NodeResultOutput].Label))

	b.WriteString("\n    %% 边\n")
	b.WriteString("    START --> input_parser\n")
	b.WriteString("    input_parser --> env_init\n")
	b.WriteString("    env_init --> audio_fetch_subgraph\n")
	b.WriteString("    audio_fetch_subgraph --> asr_transcribe\n")
	b.WriteString("    asr_transcribe -->|LLM 启用| llm_optimize\n")
	b.WriteString("    asr_transcribe -->|LLM 关闭| result_output\n")
	b.WriteString("    llm_optimize --> result_output\n")
	b.WriteString("    result_output --> END\n")

	b.WriteString("\n    %% 样式\n")
	b.WriteString(fmt.Sprintf("    style %s fill:#e1f5fe,stroke:#0288d1\n", graph.NodeInputParser))
	b.WriteString(fmt.Sprintf("    style %s fill:#e1f5fe,stroke:#0288d1\n", graph.NodeEnvInit))
	b.WriteString(fmt.Sprintf("    style %s fill:#fff3e0,stroke:#f57c00,stroke-dasharray: 5 5\n", graph.NodeAudioFetch))
	b.WriteString(fmt.Sprintf("    style %s fill:#e8f5e9,stroke:#388e3c\n", graph.NodeASR))
	b.WriteString(fmt.Sprintf("    style %s fill:#f3e5f5,stroke:#7b1fa2\n", graph.NodeLLMOptimize))
	b.WriteString(fmt.Sprintf("    style %s fill:#e8f5e9,stroke:#388e3c\n", graph.NodeResultOutput))
	b.WriteString("```\n")
	return b.String()
}

// AudioSubGraphMermaid returns a Mermaid flowchart for the audio fetch subgraph.
func AudioSubGraphMermaid() string {
	var b strings.Builder
	b.WriteString("```mermaid\n")
	b.WriteString("graph TD\n")
	b.WriteString("    %% 音频获取子图\n")
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeAudioCacheCheck, audioSubNodeStyles[subgraphs.NodeAudioCacheCheck].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeReadCacheMetadata, audioSubNodeStyles[subgraphs.NodeReadCacheMetadata].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodePlatformRoute, audioSubNodeStyles[subgraphs.NodePlatformRoute].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeDirectAudio, audioSubNodeStyles[subgraphs.NodeDirectAudio].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeFallbackVideo, audioSubNodeStyles[subgraphs.NodeFallbackVideo].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeFormatAudio, audioSubNodeStyles[subgraphs.NodeFormatAudio].Label))
	b.WriteString(fmt.Sprintf("    %s[%s]\n", subgraphs.NodeExtractMetadata, audioSubNodeStyles[subgraphs.NodeExtractMetadata].Label))

	b.WriteString("\n    %% 边\n")
	b.WriteString("    SUB_START --> audio_cache_check\n")
	b.WriteString("    audio_cache_check -->|缓存命中| audio_read_cache_metadata\n")
	b.WriteString("    audio_cache_check -->|缓存未命中| platform_route\n")
	b.WriteString("    audio_read_cache_metadata --> SUB_END\n")
	b.WriteString("    platform_route --> direct_audio_download\n")
	b.WriteString("    direct_audio_download -->|成功| format_audio\n")
	b.WriteString("    direct_audio_download -->|失败| fallback_video_extract\n")
	b.WriteString("    fallback_video_extract --> format_audio\n")
	b.WriteString("    format_audio --> extract_metadata\n")
	b.WriteString("    extract_metadata --> SUB_END\n")

	b.WriteString("\n    %% 样式\n")
	b.WriteString(fmt.Sprintf("    style %s fill:#fff9c4,stroke:#fbc02d\n", subgraphs.NodeAudioCacheCheck))
	b.WriteString(fmt.Sprintf("    style %s fill:#f5f5f5,stroke:#9e9e9e\n", subgraphs.NodeReadCacheMetadata))
	b.WriteString(fmt.Sprintf("    style %s fill:#e3f2fd,stroke:#1565c0\n", subgraphs.NodePlatformRoute))
	b.WriteString(fmt.Sprintf("    style %s fill:#e8f5e9,stroke:#388e3c\n", subgraphs.NodeDirectAudio))
	b.WriteString(fmt.Sprintf("    style %s fill:#ffebee,stroke:#d32f2f\n", subgraphs.NodeFallbackVideo))
	b.WriteString(fmt.Sprintf("    style %s fill:#e8f5e9,stroke:#388e3c\n", subgraphs.NodeFormatAudio))
	b.WriteString(fmt.Sprintf("    style %s fill:#f3e5f5,stroke:#7b1fa2\n", subgraphs.NodeExtractMetadata))
	b.WriteString("```\n")
	return b.String()
}

// AllGraphsMarkdown returns a complete markdown document with both graphs.
func AllGraphsMarkdown() string {
	var b strings.Builder
	b.WriteString("# Video2MD Eino Workflow Graph\n\n")
	b.WriteString("## 主工作流 DAG\n\n")
	b.WriteString("主流程采用线性 DAG + 条件分支结构，LLM 优化作为可选分支。\n\n")
	b.WriteString(MainGraphMermaid())
	b.WriteString("\n## 多平台音频获取子图\n\n")
	b.WriteString("将多平台适配、双模式降级、缓存校验等复杂逻辑封装为独立子图。\n\n")
	b.WriteString(AudioSubGraphMermaid())
	b.WriteString("\n---\n")
	b.WriteString(fmt.Sprintf("> 由 `pkg/graphviz` 自动生成 at %s\n", "runtime"))
	return b.String()
}

// MainGraphDOT returns a Graphviz DOT format string for the main workflow.
func MainGraphDOT() string {
	var b strings.Builder
	b.WriteString("digraph video2md_main {\n")
	b.WriteString("    rankdir=LR;\n")
	b.WriteString("    node [fontname=\"Arial\"];\n")
	b.WriteString("    edge [fontname=\"Arial\"];\n\n")
	b.WriteString("    START [shape=oval, style=filled, fillcolor=\"#a5d6a7\"];\n")
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=box, style=filled, fillcolor=\"#e1f5fe\"];\n", graph.NodeInputParser, mainNodeStyles[graph.NodeInputParser].Label))
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=box, style=filled, fillcolor=\"#e1f5fe\"];\n", graph.NodeEnvInit, mainNodeStyles[graph.NodeEnvInit].Label))
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=hexagon, style=filled, fillcolor=\"#fff3e0\"];\n", graph.NodeAudioFetch, mainNodeStyles[graph.NodeAudioFetch].Label))
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=box, style=filled, fillcolor=\"#e8f5e9\"];\n", graph.NodeASR, mainNodeStyles[graph.NodeASR].Label))
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=box, style=filled, fillcolor=\"#f3e5f5\"];\n", graph.NodeLLMOptimize, mainNodeStyles[graph.NodeLLMOptimize].Label))
	b.WriteString(fmt.Sprintf("    %s [label=\"%s\", shape=box, style=filled, fillcolor=\"#e8f5e9\"];\n", graph.NodeResultOutput, mainNodeStyles[graph.NodeResultOutput].Label))
	b.WriteString("    END [shape=oval, style=filled, fillcolor=\"#ef9a9a\"];\n\n")
	b.WriteString("    START -> input_parser;\n")
	b.WriteString("    input_parser -> env_init;\n")
	b.WriteString("    env_init -> audio_fetch_subgraph;\n")
	b.WriteString("    audio_fetch_subgraph -> asr_transcribe;\n")
	b.WriteString("    asr_transcribe -> llm_optimize [label=\"LLM 启用\"];\n")
	b.WriteString("    asr_transcribe -> result_output [label=\"LLM 关闭\"];\n")
	b.WriteString("    llm_optimize -> result_output;\n")
	b.WriteString("    result_output -> END;\n")
	b.WriteString("}\n")
	return b.String()
}
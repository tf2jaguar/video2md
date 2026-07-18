package graph

import (
	"context"
	"errors"
	"fmt"
)

const (
	NodeInputParser  = "input_parser"
	NodeEnvInit      = "env_init"
	NodeAudioFetch   = "audio_fetch_subgraph"
	NodeASR          = "asr_transcribe"
	NodeLLMOptimize  = "llm_optimize"
	NodeResultOutput = "result_output"
)

type NodeFunc func(context.Context, *Context) (*Context, error)

type MainNodes struct {
	ParseInput      NodeFunc
	InitEnvironment NodeFunc
	TranscribeASR   NodeFunc
	OptimizeWithLLM NodeFunc
	OutputResult    NodeFunc
}

type AudioNodes struct {
	ResolveSource           NodeFunc
	CheckAudioCache         NodeFunc
	ReadAudioCacheMetadata  NodeFunc
	AcquireAudio            NodeFunc
	DownloadVideoAndExtract NodeFunc
	FormatAudioToMP3        NodeFunc
	WriteAudioMetadata      NodeFunc
}

type RetryableError struct {
	Err error
}

func (e RetryableError) Error() string {
	return e.Err.Error()
}

func (e RetryableError) Unwrap() error {
	return e.Err
}

type NonRetryableError struct {
	Err error
}

func (e NonRetryableError) Error() string {
	return e.Err.Error()
}

func (e NonRetryableError) Unwrap() error {
	return e.Err
}

func Retryable(err error) error {
	if err == nil {
		return nil
	}
	return RetryableError{Err: err}
}

func NonRetryable(err error) error {
	if err == nil {
		return nil
	}
	return NonRetryableError{Err: err}
}

func IsRetryable(err error) bool {
	var retryable RetryableError
	return errors.As(err, &retryable)
}

func IsNonRetryable(err error) bool {
	var nonRetryable NonRetryableError
	return errors.As(err, &nonRetryable)
}

func MissingNodeError(name string) error {
	return fmt.Errorf("missing graph node implementation: %s", name)
}

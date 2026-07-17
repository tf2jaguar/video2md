package graph

import (
	"context"
	"time"

	"github.com/cloudwego/eino/compose"

	"video2md/pkg/logger"
	"video2md/pkg/retry"
)

func BuildWorkflow(nodes MainNodes, audioSubGraph *compose.Graph[*Context, *Context]) (compose.Runnable[*Context, *Context], error) {
	if err := validateMainNodes(nodes); err != nil {
		return nil, err
	}
	if audioSubGraph == nil {
		return nil, MissingNodeError(NodeAudioFetch)
	}

	g := compose.NewGraph[*Context, *Context]()

	if err := g.AddLambdaNode(NodeInputParser, LambdaNode(NodeInputParser, nodes.ParseInput)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeEnvInit, LambdaNode(NodeEnvInit, nodes.InitEnvironment)); err != nil {
		return nil, err
	}
	if err := g.AddGraphNode(NodeAudioFetch, audioSubGraph); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeASR, LambdaNode(NodeASR, nodes.TranscribeASR)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeLLMOptimize, LambdaNode(NodeLLMOptimize, nodes.OptimizeWithLLM)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeResultOutput, LambdaNode(NodeResultOutput, nodes.OutputResult)); err != nil {
		return nil, err
	}

	if err := g.AddEdge(compose.START, NodeInputParser); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeInputParser, NodeEnvInit); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeEnvInit, NodeAudioFetch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeAudioFetch, NodeASR); err != nil {
		return nil, err
	}
	branch := compose.NewGraphBranch(func(_ context.Context, in *Context) (string, error) {
		if in.Config.LLM.Enabled {
			return NodeLLMOptimize, nil
		}
		return NodeResultOutput, nil
	}, map[string]bool{
		NodeLLMOptimize:  true,
		NodeResultOutput: true,
	})
	if err := g.AddBranch(NodeASR, branch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeLLMOptimize, NodeResultOutput); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeResultOutput, compose.END); err != nil {
		return nil, err
	}

	return g.Compile(context.Background(), compose.WithGraphName("video2md_main_workflow"))
}

func LambdaNode(name string, fn NodeFunc) *compose.Lambda {
	wrapped := retryNode(name, fn)
	return compose.InvokableLambda(func(ctx context.Context, in *Context) (*Context, error) {
		return wrapped(ctx, in)
	}, compose.WithLambdaType(name))
}

func retryNode(name string, fn NodeFunc) NodeFunc {
	return func(ctx context.Context, in *Context) (*Context, error) {
		attempts := 1
		if in != nil && in.Config.Download.RetryTimes > 0 {
			attempts += in.Config.Download.RetryTimes
		}

		var out *Context
		err := retry.DoIf(ctx, attempts,
			func(attempt int) time.Duration {
				return time.Duration(attempt) * time.Second
			},
			IsRetryable,
			func(attempt retry.Attempt) {
				logger.FromContext(ctx).Warn("retrying node after retryable error", map[string]any{
					"node":    name,
					"attempt": attempt.Index,
					"error":   attempt.Error.Error(),
				})
			},
			func() error {
				var err error
				out, err = fn(ctx, in)
				return err
			})
		if err != nil {
			return out, err
		}
		return out, nil
	}
}

func validateMainNodes(nodes MainNodes) error {
	checks := map[string]NodeFunc{
		NodeInputParser:  nodes.ParseInput,
		NodeEnvInit:      nodes.InitEnvironment,
		NodeASR:          nodes.TranscribeASR,
		NodeLLMOptimize:  nodes.OptimizeWithLLM,
		NodeResultOutput: nodes.OutputResult,
	}
	for name, fn := range checks {
		if fn == nil {
			return MissingNodeError(name)
		}
	}
	return nil
}

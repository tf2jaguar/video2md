package subgraphs

import (
	"context"

	"github.com/cloudwego/eino/compose"

	"video2md/internal/graph"
	"video2md/pkg/config"
)

const (
	NodeResolveSource     = "resolve_source"
	NodeAudioCacheCheck   = "audio_cache_check"
	NodeReadCacheMetadata = "audio_read_cache_metadata"
	NodeAcquireAudio      = "acquire_audio"
	NodeFallbackVideo     = "fallback_video_extract"
	NodeFormatAudio       = "format_audio"
	NodeWriteMetadata     = "write_metadata"
)

func BuildAudioFetchSubGraph(nodes graph.AudioNodes) (*compose.Graph[*graph.Context, *graph.Context], error) {
	if err := validateAudioNodes(nodes); err != nil {
		return nil, err
	}
	downloadRetry := func(c *config.Config) int { return c.Download.RetryTimes }

	g := compose.NewGraph[*graph.Context, *graph.Context]()

	if err := g.AddLambdaNode(NodeResolveSource, graph.LambdaNode(NodeResolveSource, nodes.ResolveSource, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeAudioCacheCheck, graph.LambdaNode(NodeAudioCacheCheck, nodes.CheckAudioCache, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeReadCacheMetadata, graph.LambdaNode(NodeReadCacheMetadata, nodes.ReadAudioCacheMetadata, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeAcquireAudio, graph.LambdaNode(NodeAcquireAudio, nodes.AcquireAudio, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeFallbackVideo, graph.LambdaNode(NodeFallbackVideo, nodes.DownloadVideoAndExtract, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeFormatAudio, graph.LambdaNode(NodeFormatAudio, nodes.FormatAudioToMP3, downloadRetry)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeWriteMetadata, graph.LambdaNode(NodeWriteMetadata, nodes.WriteAudioMetadata, downloadRetry)); err != nil {
		return nil, err
	}

	if err := g.AddEdge(compose.START, NodeResolveSource); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeResolveSource, NodeAudioCacheCheck); err != nil {
		return nil, err
	}
	cacheBranch := compose.NewGraphBranch(func(_ context.Context, in *graph.Context) (string, error) {
		if in.Audio.CacheHit {
			return NodeReadCacheMetadata, nil
		}
		return NodeAcquireAudio, nil
	}, map[string]bool{
		NodeReadCacheMetadata: true,
		NodeAcquireAudio:      true,
	})
	if err := g.AddBranch(NodeAudioCacheCheck, cacheBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeReadCacheMetadata, compose.END); err != nil {
		return nil, err
	}
	downloadBranch := compose.NewGraphBranch(func(_ context.Context, in *graph.Context) (string, error) {
		if in.Audio.AudioReady {
			return NodeFormatAudio, nil
		}
		return NodeFallbackVideo, nil
	}, map[string]bool{
		NodeFormatAudio:   true,
		NodeFallbackVideo: true,
	})
	if err := g.AddBranch(NodeAcquireAudio, downloadBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeFallbackVideo, NodeFormatAudio); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeFormatAudio, NodeWriteMetadata); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeWriteMetadata, compose.END); err != nil {
		return nil, err
	}

	return g, nil
}

func validateAudioNodes(nodes graph.AudioNodes) error {
	checks := map[string]graph.NodeFunc{
		NodeResolveSource:     nodes.ResolveSource,
		NodeAudioCacheCheck:   nodes.CheckAudioCache,
		NodeReadCacheMetadata: nodes.ReadAudioCacheMetadata,
		NodeAcquireAudio:      nodes.AcquireAudio,
		NodeFallbackVideo:     nodes.DownloadVideoAndExtract,
		NodeFormatAudio:       nodes.FormatAudioToMP3,
		NodeWriteMetadata:     nodes.WriteAudioMetadata,
	}
	for name, fn := range checks {
		if fn == nil {
			return graph.MissingNodeError(name)
		}
	}
	return nil
}

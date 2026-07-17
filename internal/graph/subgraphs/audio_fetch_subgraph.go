package subgraphs

import (
	"context"

	"github.com/cloudwego/eino/compose"

	"video2md/internal/graph"
)

const (
	NodeAudioCacheCheck   = "audio_cache_check"
	NodeReadCacheMetadata = "audio_read_cache_metadata"
	NodePlatformRoute     = "platform_route"
	NodeDirectAudio       = "direct_audio_download"
	NodeFallbackVideo     = "fallback_video_extract"
	NodeFormatAudio       = "format_audio"
	NodeExtractMetadata   = "extract_metadata"
)

func BuildAudioFetchSubGraph(nodes graph.AudioNodes) (*compose.Graph[*graph.Context, *graph.Context], error) {
	if err := validateAudioNodes(nodes); err != nil {
		return nil, err
	}

	g := compose.NewGraph[*graph.Context, *graph.Context]()

	if err := g.AddLambdaNode(NodeAudioCacheCheck, graph.LambdaNode(NodeAudioCacheCheck, nodes.CheckAudioCache)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeReadCacheMetadata, graph.LambdaNode(NodeReadCacheMetadata, nodes.ReadAudioCacheMetadata)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodePlatformRoute, graph.LambdaNode(NodePlatformRoute, nodes.RoutePlatformAdapter)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeDirectAudio, graph.LambdaNode(NodeDirectAudio, nodes.DownloadDirectAudio)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeFallbackVideo, graph.LambdaNode(NodeFallbackVideo, nodes.DownloadVideoAndExtract)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeFormatAudio, graph.LambdaNode(NodeFormatAudio, nodes.FormatAudioToMP3)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(NodeExtractMetadata, graph.LambdaNode(NodeExtractMetadata, nodes.ExtractVideoMetadata)); err != nil {
		return nil, err
	}

	if err := g.AddEdge(compose.START, NodeAudioCacheCheck); err != nil {
		return nil, err
	}
	cacheBranch := compose.NewGraphBranch(func(_ context.Context, in *graph.Context) (string, error) {
		if in.Audio.CacheHit {
			return NodeReadCacheMetadata, nil
		}
		return NodePlatformRoute, nil
	}, map[string]bool{
		NodeReadCacheMetadata: true,
		NodePlatformRoute:     true,
	})
	if err := g.AddBranch(NodeAudioCacheCheck, cacheBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeReadCacheMetadata, compose.END); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodePlatformRoute, NodeDirectAudio); err != nil {
		return nil, err
	}
	downloadBranch := compose.NewGraphBranch(func(_ context.Context, in *graph.Context) (string, error) {
		if in.Audio.DirectAudioOK {
			return NodeFormatAudio, nil
		}
		return NodeFallbackVideo, nil
	}, map[string]bool{
		NodeFormatAudio:   true,
		NodeFallbackVideo: true,
	})
	if err := g.AddBranch(NodeDirectAudio, downloadBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeFallbackVideo, NodeFormatAudio); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeFormatAudio, NodeExtractMetadata); err != nil {
		return nil, err
	}
	if err := g.AddEdge(NodeExtractMetadata, compose.END); err != nil {
		return nil, err
	}

	return g, nil
}

func validateAudioNodes(nodes graph.AudioNodes) error {
	checks := map[string]graph.NodeFunc{
		NodeAudioCacheCheck:   nodes.CheckAudioCache,
		NodeReadCacheMetadata: nodes.ReadAudioCacheMetadata,
		NodePlatformRoute:     nodes.RoutePlatformAdapter,
		NodeDirectAudio:       nodes.DownloadDirectAudio,
		NodeFallbackVideo:     nodes.DownloadVideoAndExtract,
		NodeFormatAudio:       nodes.FormatAudioToMP3,
		NodeExtractMetadata:   nodes.ExtractVideoMetadata,
	}
	for name, fn := range checks {
		if fn == nil {
			return graph.MissingNodeError(name)
		}
	}
	return nil
}

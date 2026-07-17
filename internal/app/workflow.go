package app

import (
	"github.com/cloudwego/eino/compose"

	"video2md/internal/graph"
	"video2md/internal/graph/subgraphs"
	"video2md/internal/nodes"
)

func BuildWorkflow() (compose.Runnable[*graph.Context, *graph.Context], error) {
	audioGraph, err := subgraphs.BuildAudioFetchSubGraph(nodes.AudioNodeSet())
	if err != nil {
		return nil, err
	}
	return graph.BuildWorkflow(nodes.MainNodeSet(), audioGraph)
}

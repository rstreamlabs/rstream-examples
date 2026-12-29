package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const snapshotLimit = 4096

type snapshot struct {
	Percent    int    `json:"percent"`
	ObservedAt string `json:"observed_at"`
}

func batteryServer(path string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "battery-monitor", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "read_battery",
		Description: "Read the last reported battery percentage and its measurement time. The sample may be stale.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, snapshot, error) {
		value, err := readSnapshot(path)
		if err != nil {
			return nil, snapshot{}, errors.New("battery snapshot unavailable or invalid")
		}
		return nil, value, nil
	})
	return server
}

func readSnapshot(path string) (snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return snapshot{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, snapshotLimit+1))
	if err != nil {
		return snapshot{}, err
	}
	return parseSnapshot(data)
}

func parseSnapshot(data []byte) (snapshot, error) {
	if len(data) > snapshotLimit {
		return snapshot{}, errors.New("snapshot too large")
	}
	var sample struct {
		Percent    *int      `json:"percent"`
		ObservedAt time.Time `json:"observed_at"`
	}
	if err := json.Unmarshal(data, &sample); err != nil {
		return snapshot{}, err
	}
	if sample.Percent == nil || *sample.Percent < 0 || *sample.Percent > 100 || sample.ObservedAt.IsZero() {
		return snapshot{}, errors.New("missing or invalid battery measurement")
	}
	return snapshot{Percent: *sample.Percent, ObservedAt: sample.ObservedAt.UTC().Format(time.RFC3339Nano)}, nil
}

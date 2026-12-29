package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReadSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "battery.json")
	const valid = `{"percent":0,"observed_at":"2026-03-24T11:00:00.500+01:00"}`
	writeFile(t, path, valid)
	want := snapshot{Percent: 0, ObservedAt: "2026-03-24T10:00:00.5Z"}
	if got, err := readSnapshot(path); err != nil || got != want {
		t.Fatalf("zero charge: got %+v, %v, want %+v", got, err, want)
	}
	for name, text := range map[string]string{
		"incomplete":   `{"percent":`,
		"no charge":    `{"observed_at":"2026-03-24T10:00:00Z"}`,
		"no time":      `{"percent":42}`,
		"invalid time": `{"percent":42,"observed_at":"unknown"}`,
		"negative":     strings.Replace(valid, ":0,", ":-1,", 1),
		"above 100":    strings.Replace(valid, ":0,", ":101,", 1),
		"oversized":    valid + strings.Repeat(" ", snapshotLimit),
		"two values":   valid + valid,
	} {
		t.Run(name, func(t *testing.T) {
			writeFile(t, path, text)
			if _, err := readSnapshot(path); err == nil {
				t.Fatal("accepted invalid snapshot")
			}
		})
	}
}

func TestPrivateSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "battery.json")
	serverConn, clientConn := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- serveSession(ctx, serverConn, path) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientConn, Writer: clientConn}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "read_battery" || tools.Tools[0].Annotations == nil || !tools.Tools[0].Annotations.ReadOnlyHint {
		t.Fatalf("unexpected tools: %v", tools.Tools)
	}
	call := func(args any) (*mcp.CallToolResult, error) {
		return session.CallTool(ctx, &mcp.CallToolParams{Name: "read_battery", Arguments: args})
	}
	missing, err := call(struct{}{})
	if err != nil || !missing.IsError {
		t.Fatalf("missing file: got %v, %v", missing, err)
	}
	raw, err := json.Marshal(missing)
	if err != nil || strings.Contains(string(raw), path) {
		t.Fatalf("error exposed the local path or failed to encode: %s, %v", raw, err)
	}
	writeFile(t, path, `{"percent":64,"observed_at":"2026-03-24T10:01:00Z","private_note":"omit"}`)
	if r, err := call(map[string]string{"path": "another.json"}); err == nil && !r.IsError {
		t.Fatal("tool accepted a client-supplied path")
	}
	for _, pct := range []int{64, 0} {
		if pct == 0 {
			writeFile(t, path, `{"percent":0,"observed_at":"2026-03-24T10:02:00Z"}`)
		}
		result, err := call(struct{}{})
		if err != nil || result.IsError {
			t.Fatalf("read: got %v, %v", result, err)
		}
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var got snapshot
		wantTime := "2026-03-24T10:01:00Z"
		if pct == 0 {
			wantTime = "2026-03-24T10:02:00Z"
		}
		if err := json.Unmarshal(data, &got); err != nil || got.Percent != pct || got.ObservedAt != wantTime || strings.Contains(string(data), "omit") {
			t.Fatalf("unexpected snapshot: %s, %v", data, err)
		}
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("server did not stop after the client disconnected")
	}
}

func TestCancelOpenSession(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	done := make(chan error, 1)
	go func() { done <- serveSession(ctx, serverConn, "unused") }()
	if _, err := clientConn.Write([]byte("{")); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cancellation did not interrupt a partial message")
	}
}

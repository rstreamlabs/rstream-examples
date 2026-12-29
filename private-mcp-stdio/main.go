package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rstreamlabs/rstream-go"
	"github.com/rstreamlabs/rstream-go/config"
)

const tunnelName = "battery-monitor"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "read" {
		return read(ctx, os.Stdout)
	}
	if len(args) == 2 && args[0] == "serve" {
		return serve(ctx, args[1])
	}
	return errors.New("usage: private-mcp-stdio serve <snapshot.json> | read")
}

func serve(ctx context.Context, path string) error {
	client, err := config.NewClientFromEnv()
	if err != nil {
		return err
	}
	defer client.Close()
	control, err := client.Connect(ctx, nil)
	if err != nil {
		return fmt.Errorf("connect to the Engine: %w", err)
	}
	defer control.Close()
	tunnel, err := control.CreateTunnel(ctx, rstream.TunnelProperties{
		Name:    rstream.StringPtr(tunnelName),
		Type:    rstream.TunnelTypePtr(rstream.TunnelTypeBytestream),
		Publish: rstream.BoolPtr(false),
	})
	if err != nil {
		return fmt.Errorf("create private tunnel: %w", err)
	}
	listener, ok := tunnel.(rstream.BytestreamTunnel)
	if !ok {
		return errors.Join(errors.New("expected a bytestream tunnel"), tunnel.Close())
	}
	log.Printf("waiting for MCP clients on rstrm://%s", tunnelName)
	return acceptSessions(ctx, listener, path)
}

func acceptSessions(parent context.Context, listener net.Listener, path string) error {
	var sessions sync.WaitGroup
	defer sessions.Wait()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	closeListener := sync.OnceFunc(func() {
		if err := listener.Close(); err != nil && ctx.Err() == nil {
			log.Printf("close private tunnel: %v", err)
		}
	})
	defer closeListener()
	stop := context.AfterFunc(ctx, closeListener)
	defer stop()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept private stream: %w", err)
		}
		sessions.Go(func() {
			if err := serveSession(ctx, conn, path); err != nil && ctx.Err() == nil {
				log.Printf("MCP session: %v", err)
			}
		})
	}
}

func serveSession(ctx context.Context, conn net.Conn, path string) error {
	defer conn.Close()
	server := batteryServer(path)
	// The connection carries both directions. Let the writer close it.
	transport := &mcp.IOTransport{Reader: io.NopCloser(conn), Writer: conn, MaxLineLength: 64 << 10}
	return server.Run(ctx, transport)
}

func read(ctx context.Context, output io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "battery-reader", Version: "1.0.0"}, nil)
	command := exec.CommandContext(ctx, "rstream", "nc", "rstrm://"+tunnelName)
	command.Stderr = os.Stderr
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		return fmt.Errorf("start MCP session: %w", err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "read_battery", Arguments: struct{}{}})
	if err != nil {
		return fmt.Errorf("call read_battery: %w", err)
	}
	if result.IsError || result.StructuredContent == nil {
		return errors.New("read_battery returned no valid snapshot")
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		return err
	}
	value, err := parseSnapshot(raw)
	if err != nil {
		return fmt.Errorf("invalid read_battery result: %w", err)
	}
	return json.NewEncoder(output).Encode(value)
}

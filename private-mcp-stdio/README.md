# Connect a local MCP client to a private device over stdio

A private MCP server gives an agent access to the operations an application
exposes on a remote device. If the agent's MCP client supports stdio, the
session can run over a private rstream tunnel without a public endpoint,
a local HTTP listener or a shell on the device.

The Go application exposes one read-only tool, `read_battery`. It returns
the last reported charge along with the time of the measurement. A device
can keep answering calls long after a sensor has stopped updating, so the
tool preserves the sensor's timestamp on every read.

## How the connection works

The client starts `rstream nc rstrm://battery-monitor` locally. It writes MCP
messages to the process's standard input and reads replies from its
standard output. The CLI opens a private byte stream to the named tunnel.

On the device, the [Go SDK](https://rstream.io/docs/integrations/go-sdk/tunnel-runtime)
registers the tunnel with `Publish` set to `false`. Each accepted stream
carries one MCP session. The [MCP Go SDK](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp#IOTransport)
reads and writes newline-delimited JSON on that stream. The device
application writes diagnostics to its own standard error so that they
never appear in the client's protocol stream.

Both sides connect outbound to the Engine. The device application stays
running between sessions. When the client exits, only its stream closes.

## Prepare the two machines

Use Go 1.27.5 or later for the example and the
[rstream CLI](https://rstream.io/download) on the client machine.
Run the commands below from `private-mcp-stdio`.

Configure both machines for the same [private tunnel](https://rstream.io/docs/tunnels/private-tunnels)
environment. You can use two terminals on one machine for a first run.

- On a hosted Pro or Enterprise project, the device needs permission to
  register the tunnel and the caller needs permission to dial it. Use
  [credential restrictions](https://rstream.io/docs/security/fine-grained-tokens)
  to limit access. Restrict who can register the name as well as who
  can connect to it.
- For a self-hosted [Community Edition Engine](https://rstream.io/docs/tunnels/self-hosted),
  configure each application with the Engine address, a locally signed
  token and trust for the Engine certificate.

Every client that can dial this tunnel can read the same measurement.
Use it in a trusted environment. If different callers need different
permissions, enforce them in the application.

The local command runs under the MCP client's account and uses its
rstream credentials. When the agent must have no access to those
credentials, run the dialer under a separate identity outside the
agent's environment. The configuration below assumes a trusted client.

## Start the application on the device

Create a sample reading in a new directory. The timestamp is fixed so
that you can check it against the reply.

```sh
dir=$(mktemp -d)
printf '%s\n' '{"percent":64,"observed_at":"2026-03-24T11:00:00Z"}' > "$dir/battery.json"
go run . serve "$dir/battery.json"
```

Leave the process running once it reports
`waiting for MCP clients on rstrm://battery-monitor`.

## Read the measurement on the client machine

The included Go client starts the CLI as a subprocess, opens a session
and calls the tool once.

```sh
go run . read
```

Expect the measurement from the device, including its original timestamp.

```json
{"percent":64,"observed_at":"2026-03-24T11:00:00Z"}
```

To use an existing MCP client, register a stdio server with these command
and argument fields. The surrounding configuration depends on the client.

```json
{
  "command": "rstream",
  "args": ["nc", "rstrm://battery-monitor"]
}
```

Call `read_battery` with an empty object. The device operator chooses the
file at startup. The tool takes no path or command from the caller.
It reads the file again on each call. If the measurement is missing or
invalid, the tool returns an error. A reading of zero is a valid result.

When integrating a sensor, write a complete snapshot to a temporary file
and rename it over the previous one on the same filesystem. Keep the
sample time supplied by the sensor. Compare it with the current time
only if the clocks are synchronized.

Stop the device application with Ctrl+C to withdraw the tunnel. A new
client call should fail without returning a measurement.

## Verify the example locally

```sh
go test ./...
```

The tests use an in-memory connection and temporary files. They cover
tool discovery, rejected arguments, missing data, updated readings and
session shutdown. To check the private connection as well, run the two
processes above.

For an existing MCP server that accepts HTTP requests, follow the
[Streamable HTTP guide](../skills/rstream-private-mcp/SKILL.md).
To run remote commands using the rstream CLI’s own MCP server, see
[WebTTY over MCP](https://rstream.io/docs/webtty/mcp).

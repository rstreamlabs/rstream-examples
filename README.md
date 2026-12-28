# rstream application examples

Applications and devices use outbound rstream tunnels to publish an
endpoint or reach a private service. These examples show how to serve
HTTP requests, distribute inference across a pool of workers and adapt
a live video stream to the available bandwidth.

Get the source with Git.

```sh
git clone https://github.com/rstreamlabs/rstream-examples.git
cd rstream-examples
```

For a first tunnel, follow the [FastAPI example](python-fastapi-rstream-tunnel) from this repository root. Each example gives its working directory, prerequisites and expected result.
See [prepare access](docs/000-running-examples.md) to choose between a
hosted project, a direct Engine and local fixtures.

## Serve a web application

| Example | What you can run |
| --- | --- |
| [FastAPI](python-fastapi-rstream-tunnel) | Serve an async Python application over HTTP, then add caller authentication or dial it privately. |
| [Boost.Beast](cpp-beast-rstream-tunnel) | Run a C++ coroutine HTTP server on Asio tunnel sockets. |
| [Next.js preview](nextjs-rstream-preview) | Publish a self-hosted Node app and receive a signed webhook. |

## Reach an existing service

| Example | What you can run |
| --- | --- |
| [Homelab services](homelab-rstream) | Publish Grafana while keeping Prometheus accessible only from the host and the Compose network. |
| [Private PostgreSQL](private-postgres-access) | Connect standard database tools through a local relay and a private tunnel. |
| [SSH over TCP](published-tcp-ssh) | Reach an SSH server via a published TCP address using public-key authentication. |
| [Private egress gateway](private-masque-egress-gateway) | Relay TCP with HTTP CONNECT and UDP with MASQUE CONNECT-UDP over HTTP/3. Restrict which destinations the gateway can reach. |

## Connect an agent to a private MCP server

For Streamable HTTP, the choice of transport depends on where the MCP
client runs. The [private MCP guide](skills/rstream-private-mcp/SKILL.md)
covers a local adapter for an existing server and a Python integration
that runs without a listening port in either application.

## Connect workers and media sources

| Example | What you can run |
| --- | --- |
| [Private LLM mesh](private-llm-mesh) | Stream inference from a local-model worker, then discover and route across a pool. |
| [Vision inference](python-vision-inference) | Send frames to private inference workers and render detections at the edge. |
| [Adaptive real-time video streaming](webrtc-video) | Adjust the encoder to the available uplink. Connect a browser directly or distribute one WebRTC stream through MediaMTX. |
| [Netcat media](netcat-media-streaming) | Deliver GStreamer or FFmpeg media over rstream streams and datagrams. |

## Contributing and security

See [Contributing](CONTRIBUTING.md) for development and verification.
Open a [GitHub issue](https://github.com/rstreamlabs/rstream-examples/issues)
for usage questions or reproducible bugs. Follow the [security
policy](SECURITY.md) for vulnerability reports. The examples are licensed
under [Apache-2.0](LICENSE).

# Run an rstream example

From the root of the checkout, choose an application in the
[example catalog](../README.md). Follow its working-directory instructions, prerequisites, run
commands and expected result. The [Next.js preview](../nextjs-rstream-preview/README.md)
has a loopback path you can try before configuring rstream.

## Stream live video and distribute inference

For live video, start with the [adaptive WebRTC producer](../webrtc-video/producer/README.md#inspect-adaptive-bitrate-locally).
The local test pattern shows how receiver feedback affects the GStreamer
encoder. To share the feed over one device uplink, compare the
[direct and MediaMTX profiles](../webrtc-video/distributor/docs/000-profiles.md).

For [distributed inference](../python-vision-inference/README.md), the device
sends frames to a worker over a private tunnel and receives detections in
return. The browser connects to a separate HTTPS viewer on the device.

## Call a private MCP tool from an agent

For [MCP over Streamable HTTP](../skills/rstream-private-mcp/SKILL.md),
start the service before the client. With an existing HTTP server, run
the adapter where the MCP client can reach its loopback port. If neither
application can listen, the Python example uses ASGI on the server and
a custom HTTP transport on the client.

Both examples read a simulated temperature. Check the result of the
tool call as well as the list of tools. A server may list a tool and
still deny a particular caller permission to use it.

For a [stdio client](../private-mcp-stdio/README.md), start the Go
application on the device. Run the reader on the client machine and
compare the time of the measurement with the timestamp in the source file.

## Choose how the example connects

| Where it runs | What to configure |
| --- | --- |
| Hosted project | Install the CLI and select the project that permits the example's tunnel type. Give unattended services their own scoped identity. |
| Self-hosted Engine | Choose an example that supports the Engine's capabilities. Supply a direct Engine context, the agent credential and its CA bundle when required. |
| Application-managed device | Follow the example's provisioning flow. The backend issues scoped runtime configuration; the device authenticates to that backend with its application identity. |
| Local test fixture | Follow the example's verification command. Unit and local fixture checks run independently of a hosted project. |

To select a hosted project, [install the CLI](https://rstream.io/docs/getting-started/installation)
and sign in if needed.

```sh
rstream login
```

Once signed in, list the projects available to your account.

```sh
rstream project list
```

Choose an endpoint from the list and substitute it for `my-project-endpoint`.
If the list is empty, create a project in the [Dashboard](https://rstream.io/dashboard)
or ask for access to an existing one.

```sh
rstream project use my-project-endpoint
```

For a direct Engine, follow the [self-hosted agent setup](https://rstream.io/docs/tunnels/self-hosted/deployment#agent-context).
When the Engine uses a private CA, configure trust both for the agent
runtime and for any client that opens a published HTTPS address.

## Verify the result and stop the example

A published tunnel normally reports a URL or host and port. Use the
verification command in the sample with the access method the project
requires. For a private tunnel, start the owner before its dial client or
local relay. Use the same project or reachable Engine on both sides.

Stop example processes in the order shown in their guides and remove any
test credentials you provisioned. Use [Testing](001-testing.md) when you
need unit tests, a repeatable runtime check or a load scenario.

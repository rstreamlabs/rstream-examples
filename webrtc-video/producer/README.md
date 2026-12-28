# WebRTC video producer

The Go producer streams adaptive real-time video over WebRTC. With [adaptive bitrate](#inspect-adaptive-bitrate-locally) enabled, Pion estimates the available bandwidth from receiver feedback and the producer adjusts the GStreamer encoder while it runs. The quick start uses a fixed bitrate to check playback first.

## Quick start

Install the Go version in `go.mod`, a C compiler, `pkg-config`, GStreamer development files and Node.js 24 with npm. Use the [native dependency commands](docs/000-build.md#requirements) for macOS or Ubuntu/Debian. For a public viewer URL, install the rstream CLI and sign in if needed.

```sh
rstream login
```

Replace `your-project-endpoint` with the endpoint of the project that will publish the demo.

```sh
rstream project use your-project-endpoint
```

From the root of the examples checkout, enter the producer directory and build its embedded viewer. Start it with the H.264 test-pattern profile.

```sh
cd webrtc-video/producer
make build
./webrtc-video-producer -config ./config.h264.yaml
```

Open the logged `Public URL` and select **Start streaming**. A working session shows **Peer** as `connected`, **ICE** as `connected` or `completed`, and **Playback** as `Playing` while the test pattern is visible. The supplied profile publishes a viewer anyone with the URL can open. Use it with the test pattern, and press `Ctrl-C` to close the tunnel when finished.

### Play on the same machine without rstream credentials

From `webrtc-video/producer`, start the H.264 test pattern with the embedded viewer.

```sh
make run-local
```

The command writes `.tmp/config.local.yaml` with tunnel publication and producer
TURN disabled. It leaves `config.h264.yaml` unchanged.

Open `http://127.0.0.1:8080`, set **Browser ICE path** to **Direct**, and select
**Start streaming**. Expect the test pattern to play at 1280 × 720. Stop the
producer with `Ctrl-C`.

### Inspect adaptive bitrate locally

Install the [build dependencies](docs/000-build.md#requirements) and make sure port 8080 is available.
From `webrtc-video/producer`, make a local copy of
the [adaptive H.264 profile](config.test-pattern.h264.twcc-gcc.yaml) and disable
tunnel publication and TURN for this run.

```sh
make build
mkdir -p .tmp
sed -e '/^tunnel:$/,/^[^ ]/s/^  enabled: true$/  enabled: false/' \
    -e 's/^  useTurn: true$/  useTurn: false/' \
    config.test-pattern.h264.twcc-gcc.yaml > .tmp/adaptive.local.yaml
./webrtc-video-producer -config .tmp/adaptive.local.yaml
```

Open `http://127.0.0.1:8080`, set **Browser ICE path** to **Direct** and select
**Start streaming**. Compare **TWCC target** with **Encoder target**.
The first is an estimate of the available bitrate. The second is the rate
requested from the encoder after the controller applies its bounds and
update thresholds. This profile has a 2 Mbit/s minimum. If the estimate
falls below it, the encoded video can exceed the capacity of the link.

Keep the test pattern for this check. The profile allows anonymous viewing.
Review the [access settings](docs/001-configuration.md#tunnel-publication-and-authentication) before publishing a camera feed.

Local playback checks the feedback path. To observe a reduction in bandwidth
and subsequent recovery, use the [network testing guide](docs/003-network-testing.md).
Stop the producer with `Ctrl-C`.

## Choose a profile

| Profile                                                                       | Result                                                                 |
| ----------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| [H.264 test pattern](config.h264.yaml)                                        | Fixed-rate 720p30 with H.264 level 3.1.                                |
| [AV1 test pattern](config.av1.yaml)                                           | Fixed-rate AV1 with a compatible browser.                              |
| [Adaptive H.264 test pattern](config.test-pattern.h264.twcc-gcc.yaml)         | Encoder bitrate follows TWCC congestion feedback.                      |
| [Adaptive H.264 with FlexFEC](config.test-pattern.h264.twcc-gcc-flexfec.yaml) | Adds forward error correction alongside retransmission.                |
| [Provisioned H.264](config.provisioning.h264.yaml)                            | Receives scoped tunnel and TURN credentials from the Next.js platform. |
| [Discovered H.264](config.discovery.h264.yaml)                                | Publishes a stable device identity using existing project credentials. |

See [Producer configuration](docs/001-configuration.md) for the full camera and codec matrix, quality controls, optional source formats, TURN and OpenMetrics. The [Next.js platform](../platform/README.md) adds viewer authorization, and the [MediaMTX distributor](../distributor/README.md) serves several viewers over one device uplink.

## Verify or package the producer

`make test` checks the viewer types and runs the Go tests. Use the [build guide](docs/000-build.md) for full verification, the no-viewer build and static Linux packaging. For capture and signaling internals, see [Producer architecture](docs/002-architecture.md). For a reproducible degraded-link experiment, see [Media path testing](docs/003-network-testing.md) and the [qualification suite](qualification/adaptive-streaming/README.md).

The [adaptive real-time video guide](https://rstream.io/guides/build-device-to-browser-webrtc-streaming-with-rstream) covers signaling, media delivery and the choice between a direct session and a shared feed.

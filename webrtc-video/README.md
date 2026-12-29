# Adaptive real-time WebRTC video

The [video producer](producer/README.md) streams adaptive real-time video over WebRTC. On a robot with a variable uplink, the producer can adjust the GStreamer encoder’s bitrate as the available bandwidth changes. Which connection drives that adjustment depends on how you distribute the video.

In a direct session, the operator’s browser reports packet arrivals to the producer. To share a single uplink among several operators, use the [Go adapter](distributor/README.md). It reports packet arrivals to the producer and forwards the stream to MediaMTX. Each browser has its own connection to MediaMTX. If the picture freezes for just one operator, check that connection before reducing the bitrate on the robot.

In the [adaptive H.264 profile](producer/config.test-pattern.h264.twcc-gcc.yaml), [Pion interceptors](producer/internal/webrtc/api.go) feed transport-wide congestion control (TWCC) reports to the Google Congestion Control (GCC) estimator. The estimate sets a target for the encoder within the configured bitrate range.

When you publish the viewer through rstream, the HTTP tunnel carries the viewer and WebRTC signaling. ICE selects the media path, which can include a TURN relay.

| If you want to                               | Start here                                                             | First result                                                           |
| -------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Inspect adaptive bitrate on a test pattern    | [Local profile](producer/README.md#inspect-adaptive-bitrate-locally)    | Compare the bandwidth estimate with the encoder target.                 |
| Stream a device to a browser                 | [Producer quick start](producer/README.md#quick-start)                 | The embedded viewer plays a 720p H.264 test pattern from the producer. |
| Give signed-in users access to their devices | [Platform quick start](platform/README.md#run-the-application)         | A provisioned device comes online and plays in the Next.js dashboard.  |
| Serve several viewers over one device uplink | [Distributor quick start](distributor/README.md#run-with-the-platform) | Two browser sessions view one device through MediaMTX.                 |

The platform handles authentication, device inventory and scoped credentials. MediaMTX distributes one rendition over independent viewer sessions. The [native pull profile](distributor/docs/000-profiles.md) uses fixed source pacing. Use the adapter for adaptive ingest.

## Build and test both Go components

Install the [producer build dependencies](producer/docs/000-build.md#requirements) and the [distributor test dependencies](distributor/docs/004-testing.md#run-local-tests). From `webrtc-video`, run `make build` for both Go binaries or `make verify` for both local suites. Use the [platform testing guide](platform/docs/003-testing.md) for Next.js.

| Task                                                              | Guide                                                                                                                                 |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Install media dependencies and package the producer               | [Build the producer](producer/docs/000-build.md)                                                                                      |
| Choose a capture source, codec or adaptation policy               | [Producer configuration](producer/docs/001-configuration.md)                                                                          |
| Set up organization access or discover existing devices           | [Platform setup](platform/docs/000-setup.md)                                                                                          |
| Add a separate distributor host                                   | [Distributor setup](distributor/docs/001-setup.md)                                                                                    |
| Measure uplink traffic as operators join or leave                 | [Device and MediaMTX counters](distributor/docs/003-observability.md#measure-traffic-leaving-the-robot)                                |
| Enable recent recordings, distribution metrics or source controls | [Platform media capabilities](platform/docs/002-media.md)                                                                             |
| Exercise network impairment, recovery and fan-out                 | [Producer qualification](producer/qualification/adaptive-streaming/README.md), [Distributor testing](distributor/docs/004-testing.md) |
| Diagnose adaptive bitrate on a robot uplink                       | [Agent skill for direct and distributed video](../skills/rstream-robot-video/SKILL.md)                                                |

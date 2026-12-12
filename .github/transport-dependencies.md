# Go transport dependencies

The LLM worker and private MASQUE gateway use Go SDK v1.38.1 with QUIC
v0.60.0, WebTransport v0.11.1,
MASQUE v0.4.0, CONNECT-IP v0.1.0 and DTLS v3.1.15.
`TestReviewedTransportDependencyGraph` checks the linked versions.

The video producer uses Go SDK v1.39.0. The producer and distributor build
against separate module graphs with the same verified ICE v4.4.9 patch and
Transport v5. Keep their WebRTC and Interceptor fork revisions together.
The WebRTC fork uses the Interceptor feedback package. Run both Makefiles
to verify the patch and test relay restarts and congestion control.

Run `make verify` in each module. The producer requires GStreamer and Node
build tools. The worker requires its pinned llama.cpp build. Worker inference
tests also require `MODEL` to point to a suitable GGUF model.

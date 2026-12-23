# Changelog

[Native releases](https://github.com/meta-engine/metaengine-protobuf-go-nethttp/releases)

## [1.1.0]

Generated clients encode 64-bit integers as decimal strings and preserve explicit zero in singleton scalar oneofs. Streaming calls use Connect JSON envelopes. The generated code follows `gofmt`.

**Migration** Regenerate the models, services and internal codec together. Use a pointer for an explicit scalar value and `nil` for absence. Make sure the server sends a valid Connect end-stream envelope.

[Generator 2.0.1](https://www.nuget.org/packages/MetaEngine.Go.Protobuf.NetHttp/2.0.1)

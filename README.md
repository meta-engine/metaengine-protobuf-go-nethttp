# metaengine-protobuf-go-nethttp

<!-- metaengine:distribution -->
[Package guide](https://www.metaengine.eu/packages/protobuf-go-nethttp) · [Go module](https://pkg.go.dev/github.com/meta-engine/metaengine-protobuf-go-nethttp) · [Native releases](https://github.com/meta-engine/metaengine-protobuf-go-nethttp/releases) · [NuGet engine](https://www.nuget.org/packages/MetaEngine.Go.Protobuf.NetHttp)

## Pinned MetaEngine CLI

For `protobuf/go-nethttp` on linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64, install the MetaEngine CLI into your project. Commit the npm lockfile with the generator configuration.

```sh
npm install --save-dev --save-exact @metaengine/cli@0.1.1
```

Use the repository-local `./node_modules/.bin/metaengine` command.
<!-- /metaengine:distribution -->

Generate idiomatic Go `net/http` clients and models from Protocol Buffers definitions.
**Self-contained — no .NET runtime required.**

Part of [MetaEngine](https://metaengine.eu).

## Upgrading to v1.1.0

Regenerate models, services and the internal codec together. The client encodes
64-bit integers as decimal strings in JSON. For a scalar in a single-member
`oneof`, pass a pointer to preserve an explicit zero and use nil for absence.

Update streaming servers to send Connect JSON envelopes and a valid end-stream
frame. A stream that closes without its terminal frame now returns an error.

## Install

**go install**

```sh
go install github.com/meta-engine/metaengine-protobuf-go-nethttp@latest
```

**Homebrew**

```sh
brew install meta-engine/tap/metaengine-protobuf-go-nethttp
```

**Shell (macOS / Linux)**

```sh
curl -fsSL https://raw.githubusercontent.com/meta-engine/metaengine-protobuf-go-nethttp/main/install.sh | sh
```

Or download a prebuilt binary for your platform from the [Releases page](https://github.com/meta-engine/metaengine-protobuf-go-nethttp/releases).

## Usage

```sh
metaengine-protobuf-go-nethttp <input> <output> <module> <package> [flags]
```

| Argument | Description |
| --- | --- |
| `input` | Protobuf `.proto` file path |
| `output` | Output directory for the generated code |
| `module` | Go module name (e.g. `github.com/acme/api`) |
| `package` | Go package name (e.g. `client`) |

### Example

```sh
metaengine-protobuf-go-nethttp service.proto ./client github.com/acme/api client \
  --documentation --retries 3
```

### Flags

| Flag | Description |
| --- | --- |
| `--documentation` | Generate Go doc comments |
| `--timeout <seconds>` | Set the HTTP client timeout |
| `--base-url-env <name>` | Read the base URL from this environment variable at runtime |
| `--bearer-auth <env>` | Add bearer-token auth; the token is read from this environment variable |
| `--bearer-header <name>` | Use a custom header name for the bearer token (with `--bearer-auth`) |
| `--basic-auth <userEnv:passEnv>` | Add basic auth; username/password read from these environment variables |
| `--retries [n]` | Retry failed requests, optionally capping at `n` attempts |
| `--header <name:env>` | Add a custom request header sourced from an environment variable (repeatable) |
| `--middleware` | Generate a request/response middleware hook on the client |
| `--clean` | Remove stale files from the output directory before writing |
| `--verbose` | Verbose logging |

Generated clients speak the gRPC-Connect protocol over `net/http`, take a `context.Context`, use
pointers for optional fields, and surface RPC failures as Connect protocol errors.

## License

MIT

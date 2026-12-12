# Development

## Dynamic Command Registration

The CLI uses reflection to automatically register commands from the Equinix SDK. This approach:

- **Automatically discovers** all API services in the SDK client
- **Generates commands** for each service and method at build time
- **Reduces maintenance** - new SDK services are automatically available
- **Ensures consistency** - command structure mirrors the SDK structure

## How services are wired up

Each service the CLI exposes is one line in `internal/services/catalog.go`:

```go
define("fabricv4", fabricv4.NewConfiguration, fabricv4.NewAPIClient),
```

`define` is generic over the SDK package's `Configuration` and `APIClient`
types, so a mismatched pair fails to compile. `cmd/service_commands.go` builds
one command per catalog entry with the shared `--debug` and `--format` flags,
loads `cmd/descriptions/<service>.json` for help text, and registers the
subcommands from the SDK client. No service has its own `cmd` or `internal`
file.

## Adding one New Service

To onboard a single new Equinix service (e.g., fabricv5):

```sh
make onboard SERVICE=fabricv5
```

This fetches the SDK and writes `cmd/descriptions/<service>.json`. If the
service isn't in the catalog yet, it prints the import and `define` line to add
to `internal/services/catalog.go`. Keep both lists sorted; `make test` checks
the order and that every service has a descriptions file.

Then:
1. Ensure the SDK package exists in `github.com/equinix/equinix-sdk-go/services/<service>`
2. Run `make build` and `make test` to verify the integration
3. Run `make docs` to generate documentation

## Updating all services

To update the SDK and the descriptions of every service in the catalog:

```sh
make generate-all
```

It also lists SDK services that aren't in the catalog, without adding them.

After generating, you'll need to:
1. Review the changes to `go.mod` and `cmd/descriptions/`
2. Run `make build` and `make docs` to verify the integration

## Building

```sh
make build
```

## Testing

```sh
make test
```

CI runs the `TestE2E_` tests in the e2e workflow and everything else in the
test workflow.

## Linting

```sh
make lint
```


## Fixing linter issues

```sh
make fix
```

**NOTE:** Some linter issues may require hands-on work to address.  Where possible, the make task abov will automatically address linter issues in generated code.  It's a good idea to carefully review lint issues first to see if any of them can be fixed proactively in the shared code in `cmd/service_commands.go` or `internal/register`.

## Generating Documentation

```sh
make docs
```

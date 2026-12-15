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
and registers the subcommands from the SDK client, with help text from
`internal/descriptions/<service>_gen.go`. No service has its own `cmd` or `internal`
file.

### Descriptions

The help text comes from the SDK's doc comments. `cmd/extract-descriptions`
reads them and generates Go source, one `internal/descriptions/<service>_gen.go`
per service, made only of sorted slices, structs and strings. The linker lays
that out in the binary, so nothing is parsed at startup. Don't edit the files
by hand; run `make update SERVICE=<service>`. `make test` fails if a file no
longer matches what the SDK in `go.mod` generates.

## Adding one New Service

To onboard a single new Equinix service (e.g., fabricv5):

```sh
make onboard SERVICE=fabricv5
```

This fetches the SDK and generates `internal/descriptions/<service>_gen.go`. If the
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

It first runs `make sync-catalog`, which rewrites `internal/services/catalog.go` to
list every service in the SDK. New SDK services are onboarded and services that the
SDK dropped are removed. Do not edit the catalog by hand for this.

After generating, you'll need to:
1. Review the changes to `go.mod`, `internal/services/catalog.go` and `internal/descriptions/`
2. Run `make build` and `make docs` to verify the integration

## Automatic SDK upgrades

The `Upgrade equinix-sdk-go` workflow (`.github/workflows/upgrade_sdk.yaml`) checks for a
new SDK release every 6 hours. Renovate ignores the SDK. When a release exists, the
workflow runs `go mod tidy`, `make generate-all`, `make fmt`, `make build`, `make docs`
and the unit tests, then opens a pull request. A new SDK service is onboarded with no
manual work, and the pull request description lists it.

If a step fails, the pull request is a draft with a comment that names the failed step.
Fix the problem, push to the branch and mark the pull request as ready for review.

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

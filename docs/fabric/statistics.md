# equinix fabric statistics

Manage statistics resources

Commands for managing statistics resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-connection-stats-by-port-uuid](#get-connection-stats-by-port-uuid) | Get Stats by ID (DEPRECATED) |
| [get-port-stats-by-port-uuid](#get-port-stats-by-port-uuid) | Get Stats by ID (DEPRECATED) |

## get-connection-stats-by-port-uuid

Get Stats by ID (DEPRECATED)

This API provides service-level metrics so that you can view access and gather key information required to manage service subscription sizing and capacity **(DEPRECATED)** Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix fabric statistics get-connection-stats-by-port-uuid [flags]
```

**Options**

```
      --connection-id string   Connection UUID (required)
      --request string         JSON payload for additional optional fields not exposed as flags
      --view-point string      view-point field
```

## get-port-stats-by-port-uuid

Get Stats by ID (DEPRECATED)

This API provides service-level traffic metrics so that you can view access and gather key information required to manage service subscription sizing and capacity.**(DEPRECATED)** Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix fabric statistics get-port-stats-by-port-uuid [flags]
```

**Options**

```
      --port-id string   Port UUID (required)
      --request string   JSON payload for additional optional fields not exposed as flags
```

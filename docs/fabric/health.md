# equinix fabric health

Manage health resources

Commands for managing health resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-status](#get-status) | Get Service Status |

## get-status

Get Service Status

Retrieves the operational health status of all Equinix Fabric services, enabling customers to monitor service availability and detect potential disruptions across regions where they have a presence. Supports an optional query parameter to filter results by customer

Use --request flag to provide optional JSON payload fields.

```
equinix fabric health get-status [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

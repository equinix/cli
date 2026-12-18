# equinix internetaccessv1 eia-order

Manage eia-order resources

Commands for managing eia-order resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-order](#get-order) | Returns EIA Order details |

## get-order

Returns EIA Order details

#### Returns Order details

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 eia-order get-order [flags]
```

**Options**

```
      --order-uuid string   UUID of the checked order (required)
      --request string      JSON payload for request body fields
```

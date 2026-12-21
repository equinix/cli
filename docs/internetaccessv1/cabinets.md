# equinix internetaccessv1 cabinets

Manage cabinets resources

Commands for managing cabinets resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-cabinets](#get-cabinets) | Get list of available Cabinets |

## get-cabinets

Get list of available Cabinets

#### Only Cabinets available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 cabinets get-cabinets [flags]
```

**Options**

```
      --account-account-number string   account-account-number field
      --cage-space-id string            cage-space-id field
      --limit int                       limit field
      --location-ibx string             location-ibx field
      --offset int                      offset field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

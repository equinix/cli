# equinix internetaccessv1 cages

Manage cages resources

Commands for managing cages resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-cages](#get-cages) | Get list of available Cages |

## get-cages

Get list of available Cages

#### Only Cages available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 cages get-cages [flags]
```

**Options**

```
      --account-account-number string   account-account-number field
      --limit int                       limit field
      --location-ibx string             location-ibx field
      --offset int                      offset field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

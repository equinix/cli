# equinix internetaccessv1 patch-panels

Manage patch-panels resources

Commands for managing patch-panels resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-patch-panels](#get-patch-panels) | Get list of available Patch Panels |

## get-patch-panels

Get list of available Patch Panels

#### Only Cages available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 patch-panels get-patch-panels [flags]
```

**Options**

```
      --account-account-number string   account-account-number field
      --cabinet-space-id string         cabinet-space-id field
      --cage-space-id string            cage-space-id field
      --limit int                       limit field
      --location-ibx string             location-ibx field
      --media-types-name string         media-types-name field
      --offset int                      offset field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

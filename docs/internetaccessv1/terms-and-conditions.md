# equinix internetaccessv1 terms-and-conditions

Manage terms-and-conditions resources

Commands for managing terms-and-conditions resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-terms-and-conditions](#get-terms-and-conditions) | Retrieve terms and conditions |

## get-terms-and-conditions

Retrieve terms and conditions

#### Returns Terms And Conditions as HTML text

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 terms-and-conditions get-terms-and-conditions [flags]
```

**Options**

```
      --account-account-number string     account-account-number field
      --connectivity-source-type string   connectivity-source-type field
      --language string                   language field
      --limit int                         limit field
      --location-ibx string               location-ibx field
      --offset int                        offset field
      --product string                    product field
      --request string                    JSON payload for additional optional fields not exposed as flags
      --type-_ string                     type-_ field
```

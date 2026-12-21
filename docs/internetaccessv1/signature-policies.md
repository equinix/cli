# equinix internetaccessv1 signature-policies

Manage signature-policies resources

Commands for managing signature-policies resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-signature-policies](#get-signature-policies) | List signature policies |

## get-signature-policies

List signature policies

#### Returns list of signature policies as JSON object list

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 signature-policies get-signature-policies [flags]
```

**Options**

```
      --limit int                      limit field
      --location-country-code string   location-country-code field
      --offset int                     offset field
      --request string                 JSON payload for additional optional fields not exposed as flags
```

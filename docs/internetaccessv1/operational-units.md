# equinix internetaccessv1 operational-units

Manage operational-units resources

Commands for managing operational-units resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-operational-units](#get-operational-units) | List operational units |

## get-operational-units

List operational units

#### Returns list of operational units as JSON object list

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 operational-units get-operational-units [flags]
```

**Options**

```
      --limit int             limit field
      --location-ibx string   location-ibx field
      --offset int            offset field
      --request string        JSON payload for additional optional fields not exposed as flags
```

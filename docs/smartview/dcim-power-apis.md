# equinix smartview dcim-power-apis

Manage dcim-power-apis resources

Commands for managing dcim-power-apis resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-current-power-data](#get-current-power-data) | Retrieve current power consumption data |
| [get-trending-power-data](#get-trending-power-data) | Retrieve Trending Power Data. |
| [post-current-power-data](#post-current-power-data) | Retrieve current power consumption data |

## get-current-power-data

Retrieve current power consumption data

This powerData endpoint returns current power consumption info for input ibx, cage, cabinet, circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-power-apis get-current-power-data [flags]
```

**Options**

```
      --account-no string    account-no field
      --ibx string           ibx field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
```

## get-trending-power-data

Retrieve Trending Power Data.

Returns historical trending power draw kVA data for input ibx, cage, cabinet, circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-power-apis get-trending-power-data [flags]
```

**Options**

```
      --account-no string    account-no field
      --from-date string     from-date field
      --ibx string           ibx field
      --interval string      interval field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
      --to-date string       to-date field
```

## post-current-power-data

Retrieve current power consumption data

This powerdata endpoint returns power consumption info for all values of input level type ibx, cage, cabinet or circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-power-apis post-current-power-data [flags]
```

**Options**

```
      --power-current-post-request-account-no string              Customer Account Number
      --power-current-post-request-additional-properties string   power-current-post-request-additional-properties (JSON)
      --power-current-post-request-ibx string                     trending values
      --power-current-post-request-level-type string              power-current-post-request-level-type
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

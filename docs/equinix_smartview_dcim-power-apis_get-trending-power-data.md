## equinix smartview dcim-power-apis get-trending-power-data

Retrieve Trending Power Data.

### Synopsis

Returns historical trending power draw kVA data for input ibx, cage, cabinet, circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-power-apis get-trending-power-data [flags]
```

### Options

```
      --account-no string    account-no field
      --from-date string     from-date field
  -h, --help[=true|false]    help for get-trending-power-data
      --ibx string           ibx field
      --interval string      interval field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
      --to-date string       to-date field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview dcim-power-apis](equinix_smartview_dcim-power-apis.md)	 - Manage dcim-power-apis resources


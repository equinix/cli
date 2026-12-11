## equinix smartview dcim-power-apis post-current-power-data

Retrieve current power consumption data

### Synopsis

This powerdata endpoint returns power consumption info for all values of input level type ibx, cage, cabinet or circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-power-apis post-current-power-data [flags]
```

### Options

```
  -h, --help[=true|false]                                         help for post-current-power-data
      --power-current-post-request-account-no string              Customer Account Number
      --power-current-post-request-additional-properties string   power-current-post-request-additional-properties (JSON)
      --power-current-post-request-ibx string                     trending values
      --power-current-post-request-level-type string              power-current-post-request-level-type
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview dcim-power-apis](equinix_smartview_dcim-power-apis.md)	 - Manage dcim-power-apis resources


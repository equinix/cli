## equinix support case get-case-details-by-id

Get Case Details

### Synopsis

Retrieves detailed information for a case using its case or order number. The response includes the current status, contacts, notes, attachments, related products and other case-specific details.

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-case-details-by-id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-case-details-by-id
      --id string           Case or Order Number. (required)
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources


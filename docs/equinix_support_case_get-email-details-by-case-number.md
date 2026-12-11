## equinix support case get-email-details-by-case-number

Get email details by email ID and case number

### Synopsis

This endpoint is deprecated. This method retrieves email details by email ID and case number. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-email-details-by-case-number [flags]
```

### Options

```
      --case-number string   Case Number. (required)
      --email-id string      Email ID. (required)
  -h, --help[=true|false]    help for get-email-details-by-case-number
      --request string       JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources


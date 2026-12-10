## equinix support case list-ticket-codes

Get Ticket Codes

### Synopsis

Retrieves the ticket codes available to the authenticated user, including their classification, description, lifecycle status, and deprecation information. Use the `categories` parameter to optionally filter codes by product category. The response is paginated. Use the `limit` and `offset` query parameters to page through the results, or follow the `next` and `previous` links returned in the `pagination` object.

Use --request flag to provide optional JSON payload fields.

```
equinix support case list-ticket-codes [flags]
```

### Options

```
      --categories string   categories field (JSON or string)
  -h, --help[=true|false]   help for list-ticket-codes
      --limit int           limit field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources


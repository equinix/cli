## equinix support case get-ticket-code-request-schema

Get Request Schema And Example By Ticket Code

### Synopsis

Retrieves the request payload schema and a sample request for the specified ticket code. The response defines the fields, required values, data types, and validation constraints applicable to creating a case with the selected ticket code. The available fields, required fields, validation rules, and example values may vary depending on the ticket code. The sample request is illustrative and intended as a reference; it may differ for other ticket codes.

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-ticket-code-request-schema [flags]
```

### Options

```
      --code string         The ticket code to retrieve the request payload schema and sample request payload. See GET /support/v2/tickets/codes for the list of available ticket codes. (required)
  -h, --help[=true|false]   help for get-ticket-code-request-schema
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


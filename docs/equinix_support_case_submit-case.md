## equinix support case submit-case

Create case

### Synopsis

Creates a new case using the specified ticket code and request details. To ensure a valid request, first use GET /support/v2/tickets/codes to identify the appropriate ticket code, then use GET /support/v2/tickets/codes/{code}/schema to retrieve the fields, required values, data types, and validation rules applicable to that ticket code. Build the request payload based on the returned request payload schema and submit it using this operation. The request schema is ticket code specific and should be treated as the source of truth for the payload structure.

Use --request flag to provide optional JSON payload fields.

```
equinix support case submit-case [flags]
```

### Options

```
      --case-_-additional-properties string   case-_-additional-properties (JSON)
      --case-_-attachments string             Supporting files to attach in the case, such as a picture of a broken device. (JSON array)
      --case-_-code string                    Ticket code. See GET /support/v2/tickets/codes for the list of valid ticket codes, and GET /support/v2/tickets/codes/{code}/schema for the required fields for a given ticket code.
      --case-_-contacts string                List of persons who will be contacted for this case. (JSON array)
      --case-_-customer-reference-id string   Customer or external reference number.
      --case-_-description string             Description of the issue.
      --case-_-details string                 Additional details or requirements for case resolution. The shape depends on the ticket code — see GET /support/v2/tickets/codes/{code}/schema for the fields applicable to a given code. (JSON)
      --case-_-primary-id string              Primary reference identifier.
      --case-_-secondary-id string            Secondary reference identifier.
  -h, --help[=true|false]                     help for submit-case
      --request string                        JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources


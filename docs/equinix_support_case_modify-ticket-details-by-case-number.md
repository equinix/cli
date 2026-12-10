## equinix support case modify-ticket-details-by-case-number

Modify a case by case number

### Synopsis

This endpoint is deprecated. To add or update details for a case, please use the [Modify Case](#tag/Case/operation/modifyCaseById) endpoint to add or update details to a case. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case modify-ticket-details-by-case-number [flags]
```

### Options

```
      --case-number string                         Case number. (required)
  -h, --help[=true|false]                          help for modify-ticket-details-by-case-number
      --modify-case-additional-properties string   modify-case-additional-properties (JSON)
      --modify-case-attachments string             File(s) attached to the case. e.g. picture of broken device, scanning of a bill or charge, etc... (JSON array)
      --modify-case-text string                    Enter any modification details/additional notes to the technician.
      --request string                             JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources


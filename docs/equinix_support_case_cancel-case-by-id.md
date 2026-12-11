## equinix support case cancel-case-by-id

Cancel Case

### Synopsis

Cancels an existing case using its case or order number. A cancellation reason must be provided to explain why the case is being cancelled.

Use --request flag to provide optional JSON payload fields.

```
equinix support case cancel-case-by-id [flags]
```

### Options

```
      --cancel-case-additional-properties string   cancel-case-additional-properties (JSON)
      --cancel-case-reason string                  Enter any cancellation details.
  -h, --help[=true|false]                          help for cancel-case-by-id
      --id string                                  Case or Order Number. (required)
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


## equinix diloa private-beta-access create-private-beta-access-request

Create private beta access request

### Synopsis

Creates a request for an access to private beta Digital LOA Manager.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa private-beta-access create-private-beta-access-request [flags]
```

### Options

```
  -h, --help[=true|false]                                          help for create-private-beta-access-request
      --private-beta-access-request-additional-properties string   private-beta-access-request-additional-properties (JSON)
      --private-beta-access-request-company-name string            Name of the company of user submitting a request.
      --private-beta-access-request-email string                   Email of the user submitting a request.
      --request string                                             JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa private-beta-access](equinix_diloa_private-beta-access.md)	 - Manage private-beta-access resources


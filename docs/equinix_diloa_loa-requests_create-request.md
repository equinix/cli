## equinix diloa loa-requests create-request

Create Digital LOA Request

### Synopsis

Creates a Digital LOA request.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-requests create-request [flags]
```

### Options

```
      --create-loa-request-additional-properties string             create-loa-request-additional-properties (JSON)
      --create-loa-request-ibx string                               IBX data center identifier.
      --create-loa-request-notes string                             Additional information to be considered.
      --create-loa-request-provider-additional-properties string    create-loa-request-provider-additional-properties (JSON)
      --create-loa-request-provider-type string                     create-loa-request-provider-type
      --create-loa-request-requested-number int                     Number of requested connections.
      --create-loa-request-requestor-additional-properties string   create-loa-request-requestor-additional-properties (JSON)
      --create-loa-request-requestor-contacts string                Organization contact information. (JSON array)
  -h, --help[=true|false]                                           help for create-request
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa-requests](equinix_diloa_loa-requests.md)	 - Manage loa-requests resources


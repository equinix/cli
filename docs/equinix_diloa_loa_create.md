## equinix diloa loa create

Create Digital LOA document

### Synopsis

Creates a Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa create [flags]
```

### Options

```
      --create-loa-additional-properties string             create-loa-additional-properties (JSON)
      --create-loa-notes string                             Additional information, added to the Digital LOA document, that should be taken under consideration.
      --create-loa-products string                          Specification of services that the given LOA document is valid for. (JSON array)
      --create-loa-provider-additional-properties string    create-loa-provider-additional-properties (JSON)
      --create-loa-provider-contacts string                 Organization contact information. (JSON array)
      --create-loa-requestor-additional-properties string   create-loa-requestor-additional-properties (JSON)
      --create-loa-requestor-type string                    create-loa-requestor-type
  -h, --help[=true|false]                                   help for create
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa](equinix_diloa_loa.md)	 - Manage loa resources


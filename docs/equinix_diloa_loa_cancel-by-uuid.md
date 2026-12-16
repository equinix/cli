## equinix diloa loa cancel-by-uuid

Delete Digital LOA document

### Synopsis

Invalidates a specified Digital LOA document and sets its status to CANCELLED.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa cancel-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for cancel-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         Digital LOA document identifier. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa](equinix_diloa_loa.md)	 - Manage loa resources


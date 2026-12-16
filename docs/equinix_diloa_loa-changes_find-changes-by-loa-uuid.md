## equinix diloa loa-changes find-changes-by-loa-uuid

Get specified Digital LOA changes

### Synopsis

Returns a set of Digital LOA changes.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-changes find-changes-by-loa-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for find-changes-by-loa-uuid
      --request string      JSON payload for request body fields
      --uuid string         Digital LOA unique identifier. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa-changes](equinix_diloa_loa-changes.md)	 - Manage loa-changes resources


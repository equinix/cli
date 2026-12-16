## equinix diloa loa-changes find-change-by-uuid

Get specified Digital LOA change

### Synopsis

Returns details of a specified Digital LOA change.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-changes find-change-by-uuid [flags]
```

### Options

```
      --change-uuid string   Digital LOA change unique identifier. (required)
  -h, --help[=true|false]    help for find-change-by-uuid
      --request string       JSON payload for request body fields
      --uuid string          Digital LOA unique identifier. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa-changes](equinix_diloa_loa-changes.md)	 - Manage loa-changes resources


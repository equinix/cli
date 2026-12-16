## equinix diloa loa perform-action

Perform action on Digital LOA document.

### Synopsis

Performs an action on a given Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa perform-action [flags]
```

### Options

```
  -h, --help[=true|false]                          help for perform-action
      --request string                             JSON payload for additional optional fields not exposed as flags
      --user-action-additional-properties string   user-action-additional-properties (JSON)
      --user-action-type string                    user-action-type
      --uuid string                                Digital LOA document identifier. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa](equinix_diloa_loa.md)	 - Manage loa resources


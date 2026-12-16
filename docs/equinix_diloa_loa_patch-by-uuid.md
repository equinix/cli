## equinix diloa loa patch-by-uuid

Modify a Digital LOA document

### Synopsis

Modifies a given Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa patch-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]       help for patch-by-uuid
      --patch-document string   patch-document field (JSON or string)
      --request string          JSON payload for additional optional fields not exposed as flags
      --uuid string             Digital LOA document identifier. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa](equinix_diloa_loa.md)	 - Manage loa resources


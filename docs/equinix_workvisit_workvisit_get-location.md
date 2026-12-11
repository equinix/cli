## equinix workvisit workvisit get-location

Get Work visit Locations

### Synopsis

The Get work visit locations API returns all IBXs and related cages where the user has 'IBX Access Services Request' permission. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix workvisit workvisit get-location [flags]
```

### Options

```
      --authorization string   authorization field
      --cages string           cages field
      --detail[=true|false]    detail field
  -h, --help[=true|false]      help for get-location
      --ibxs string            ibxs field
      --request string         JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix workvisit workvisit](equinix_workvisit_workvisit.md)	 - Manage workvisit resources


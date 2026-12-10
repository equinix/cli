## equinix smartview smart-view-environment-apis get-current-environment-data

Retrieve current environmental data

### Synopsis

The API returns environment information on temperature and humidity from inputs (ibx, zone)

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-current-environment-data [flags]
```

### Options

```
      --account-no string    account-no field
  -h, --help[=true|false]    help for get-current-environment-data
      --ibx string           ibx field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-environment-apis](equinix_smartview_smart-view-environment-apis.md)	 - Manage smart-view-environment-apis resources


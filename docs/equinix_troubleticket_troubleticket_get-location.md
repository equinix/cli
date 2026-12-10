## equinix troubleticket troubleticket get-location

Get Locations(ibx, cage) Details for Trouble Ticket  Based on Trouble Ticket Permission for User

### Synopsis

This API returns list of permissible to ibx/cage/account/cabinets

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket get-location [flags]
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

* [equinix troubleticket troubleticket](equinix_troubleticket_troubleticket.md)	 - Manage troubleticket resources


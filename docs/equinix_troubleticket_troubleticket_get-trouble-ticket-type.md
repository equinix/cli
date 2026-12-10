## equinix troubleticket troubleticket get-trouble-ticket-type

Get list of all Equinix Trouble Ticket Types

### Synopsis

This operation will return all Equinix trouble ticket problems categories and corresponding details. API can be filtered by trouble ticket category.

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket get-trouble-ticket-type [flags]
```

### Options

```
      --authorization string   authorization field
      --category string        category field
  -h, --help[=true|false]      help for get-trouble-ticket-type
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


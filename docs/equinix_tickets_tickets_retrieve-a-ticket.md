## equinix tickets tickets retrieve-a-ticket

Retrieve a ticket

### Synopsis

This method retrieves a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets retrieve-a-ticket [flags]
```

### Options

```
  -h, --help[=true|false]   help for retrieve-a-ticket
      --id string           Identifier of the ticket. (required)
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix tickets tickets](equinix_tickets_tickets.md)	 - Manage tickets resources


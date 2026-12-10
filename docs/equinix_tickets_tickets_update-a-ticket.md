## equinix tickets tickets update-a-ticket

Update a Ticket

### Synopsis

This method updates a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets update-a-ticket [flags]
```

### Options

```
  -h, --help[=true|false]                             help for update-a-ticket
      --id string                                     Identifier of the ticket. (required)
      --request string                                JSON payload for additional optional fields not exposed as flags
      --tickets-modify-additional-properties string   tickets-modify-additional-properties (JSON)
      --tickets-modify-contacts string                List of persons who will be contacted for this ticket. (JSON array)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix tickets tickets](equinix_tickets_tickets.md)	 - Manage tickets resources


## equinix tickets tickets cancel-a-ticket

Cancel a ticket

### Synopsis

This method cancels a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets cancel-a-ticket [flags]
```

### Options

```
  -h, --help[=true|false]                             help for cancel-a-ticket
      --id string                                     Identifier of the ticket. (required)
      --request string                                JSON payload for additional optional fields not exposed as flags
      --tickets-cancel-additional-properties string   tickets-cancel-additional-properties (JSON)
      --tickets-cancel-attachments string             File(s) attached to the ticket. e.g. picture of broken device, scanned copy of bill or charge. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --tickets-cancel-reason string                  Description of the trouble or issue.
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix tickets tickets](equinix_tickets_tickets.md)	 - Manage tickets resources


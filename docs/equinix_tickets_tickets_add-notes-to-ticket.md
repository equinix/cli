## equinix tickets tickets add-notes-to-ticket

Add notes to ticket

### Synopsis

This method adds notes to a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets add-notes-to-ticket [flags]
```

### Options

```
  -h, --help[=true|false]                           help for add-notes-to-ticket
      --id string                                   Identifier of the ticket (required)
      --note-request-additional-properties string   note-request-additional-properties (JSON)
      --note-request-attachments string             File(s) attached to the ticket. e.g. picture of broken device, scanned copy of bill or charge. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --note-request-reference-id string            Reference identification related to troubleshooting activity.
      --note-request-text string                    The text of the note.
      --request string                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix tickets tickets](equinix_tickets_tickets.md)	 - Manage tickets resources


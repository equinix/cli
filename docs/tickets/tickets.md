# equinix tickets tickets

Manage tickets resources

Commands for managing tickets resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [add-notes-to-ticket](#add-notes-to-ticket) | Add notes to ticket |
| [cancel-a-ticket](#cancel-a-ticket) | Cancel a ticket |
| [create-a-ticket](#create-a-ticket) | Create a Ticket |
| [retrieve-a-ticket](#retrieve-a-ticket) | Retrieve a ticket |
| [update-a-ticket](#update-a-ticket) | Update a Ticket |

## add-notes-to-ticket

Add notes to ticket

This method adds notes to a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets add-notes-to-ticket [flags]
```

**Options**

```
      --id string                                   Identifier of the ticket (required)
      --note-request-additional-properties string   note-request-additional-properties (JSON)
      --note-request-attachments string             File(s) attached to the ticket. e.g. picture of broken device, scanned copy of bill or charge. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --note-request-reference-id string            Reference identification related to troubleshooting activity.
      --note-request-text string                    The text of the note.
      --request string                              JSON payload for additional optional fields not exposed as flags
```

## cancel-a-ticket

Cancel a ticket

This method cancels a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets cancel-a-ticket [flags]
```

**Options**

```
      --id string                                     Identifier of the ticket. (required)
      --request string                                JSON payload for additional optional fields not exposed as flags
      --tickets-cancel-additional-properties string   tickets-cancel-additional-properties (JSON)
      --tickets-cancel-attachments string             File(s) attached to the ticket. e.g. picture of broken device, scanned copy of bill or charge. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --tickets-cancel-reason string                  Description of the trouble or issue.
```

## create-a-ticket

Create a Ticket

This method creates a ticket at locations where a user has trouble ticket ordering permission.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets create-a-ticket [flags]
```

**Options**

```
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --tickets-create-additional-properties string              tickets-create-additional-properties (JSON)
      --tickets-create-attachments string                        File(s) attached to the ticket. e.g. picture of broken device, scanned copy of bill or charge. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --tickets-create-code string                               tickets-create-code
      --tickets-create-contacts string                           List of persons who will be contacted for this ticket. (JSON array)
      --tickets-create-customer-reference-id string              Customer Reference Number / External Reference Number.
      --tickets-create-description string                        Description of the trouble or issue.
      --tickets-create-details-billing-0010-xxxx string          tickets-create-details-billing-0010-xxxx (JSON)
      --tickets-create-details-environment-0003-xxxx string      tickets-create-details-environment-0003-xxxx (JSON)
      --tickets-create-details-hardware-0004-xxxx string         tickets-create-details-hardware-0004-xxxx (JSON)
      --tickets-create-details-layer-10000-xxxx string           tickets-create-details-layer-10000-xxxx (JSON)
      --tickets-create-details-managedservice-0006-xxxx string   tickets-create-details-managedservice-0006-xxxx (JSON)
      --tickets-create-details-metroconnect-0012-xxxx string     tickets-create-details-metroconnect-0012-xxxx (JSON)
      --tickets-create-details-network-0001-xxxx string          tickets-create-details-network-0001-xxxx (JSON)
      --tickets-create-details-power-0002-xxxx string            tickets-create-details-power-0002-xxxx (JSON)
      --tickets-create-details-security-0005-xxxx string         tickets-create-details-security-0005-xxxx (JSON)
      --tickets-create-details-smartkey-0008-xxxx string         tickets-create-details-smartkey-0008-xxxx (JSON)
      --tickets-create-details-smartview-0007-xxxx string        tickets-create-details-smartview-0007-xxxx (JSON)
      --tickets-create-primary-id string                         Primary reference identifier.
      --tickets-create-secondary-id string                       Secondary reference identifier
```

## retrieve-a-ticket

Retrieve a ticket

This method retrieves a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets retrieve-a-ticket [flags]
```

**Options**

```
      --id string        Identifier of the ticket. (required)
      --request string   JSON payload for request body fields
```

## update-a-ticket

Update a Ticket

This method updates a ticket by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix tickets tickets update-a-ticket [flags]
```

**Options**

```
      --id string                                     Identifier of the ticket. (required)
      --request string                                JSON payload for additional optional fields not exposed as flags
      --tickets-modify-additional-properties string   tickets-modify-additional-properties (JSON)
      --tickets-modify-contacts string                List of persons who will be contacted for this ticket. (JSON array)
```

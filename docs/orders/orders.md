# equinix orders orders

Manage orders resources

Commands for managing orders resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [add-notes-to-an-order](#add-notes-to-an-order) | Add notes to an order |
| [cancel-an-order](#cancel-an-order) | Cancel an order |
| [get-order-details](#get-order-details) | Retrieve an order |
| [reply-to-an-order-negotiation](#reply-to-an-order-negotiation) | Reply to an order negotiation |
| [retrieve-order-negotiations](#retrieve-order-negotiations) | Retrieve order negotiations |

## add-notes-to-an-order

Add notes to an order

This method adds notes to an order by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix orders orders add-notes-to-an-order [flags]
```

**Options**

```
      --note-request-additional-properties string   note-request-additional-properties (JSON)
      --note-request-attachments string             File(s) attached to the Orders. To learn about including attachments in your request, see POST Attachments API. (JSON array)
      --note-request-reference-id string            Unique reference ID associated with notes.
      --note-request-text string                    The text of the note
      --order-id string                             Identifier of the order (required)
      --request string                              JSON payload for additional optional fields not exposed as flags
```

## cancel-an-order

Cancel an order

This method cancels an order by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix orders orders cancel-an-order [flags]
```

**Options**

```
      --cancel-request-additional-properties string   cancel-request-additional-properties (JSON)
      --cancel-request-attachments string             File(s) attached (JSON array)
      --cancel-request-line-ids lineId                Refers to the lineId of product/service. (JSON array)
      --cancel-request-reason string                  Reason for cancellation
      --order-id string                               Identifier of the order (required)
      --request string                                JSON payload for additional optional fields not exposed as flags
```

## get-order-details

Retrieve an order

This method retrieves an order by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix orders orders get-order-details [flags]
```

**Options**

```
      --ibxs string       ibxs field (JSON or string)
      --order-id string   Identifier of the Order (required)
      --request string    JSON payload for additional optional fields not exposed as flags
```

## reply-to-an-order-negotiation

Reply to an order negotiation

This method approves or rejects an order negotiation for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix orders orders reply-to-an-order-negotiation [flags]
```

**Options**

```
      --negotiations-request-action string                  negotiations-request-action
      --negotiations-request-additional-properties string   negotiations-request-additional-properties (JSON)
      --negotiations-request-reason string                  Reason for cancelling the negotiation
      --negotiations-request-reference-id string            Unique identifier to reference specific activity or order line id.
      --order-id string                                     Identifier of the order (required)
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## retrieve-order-negotiations

Retrieve order negotiations

This method retrieves order negotiations by its ID for a user with permission to view this request.

Use --request flag to provide optional JSON payload fields.

```
equinix orders orders retrieve-order-negotiations [flags]
```

**Options**

```
      --order-id string   Identifier of the order (required)
      --request string    JSON payload for request body fields
```

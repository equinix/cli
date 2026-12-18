# equinix support case

Manage case resources

Commands for managing case resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [cancel-case-by-id](#cancel-case-by-id) | Cancel Case |
| [download-attachment](#download-attachment) | Download an attachment by case ID and attachment ID |
| [get-case-details-by-id](#get-case-details-by-id) | Get Case Details |
| [get-email-details-by-case-number](#get-email-details-by-case-number) | Get email details by email ID and case number |
| [get-ticket-code-request-schema](#get-ticket-code-request-schema) | Get Request Schema And Example By Ticket Code |
| [list-ticket-codes](#list-ticket-codes) | Get Ticket Codes |
| [modify-case-by-id](#modify-case-by-id) | Modify Case |
| [modify-ticket-details-by-case-number](#modify-ticket-details-by-case-number) | Modify a case by case number |
| [submit-case](#submit-case) | Create case |

## cancel-case-by-id

Cancel Case

Cancels an existing case using its case or order number. A cancellation reason must be provided to explain why the case is being cancelled.

Use --request flag to provide optional JSON payload fields.

```
equinix support case cancel-case-by-id [flags]
```

**Options**

```
      --cancel-case-additional-properties string   cancel-case-additional-properties (JSON)
      --cancel-case-reason string                  Enter any cancellation details.
      --id string                                  Case or Order Number. (required)
      --request string                             JSON payload for additional optional fields not exposed as flags
```

## download-attachment

Download an attachment by case ID and attachment ID

This endpoint is deprecated. Please use the [Download Attachment](/api-catalog/attachmentsv1/#tag/Attachments/operation/getAttachedFile) endpoint to download attachments. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case download-attachment [flags]
```

**Options**

```
      --attachment-id string   Attachment ID. (required)
      --case-id string         Case Number. (required)
      --request string         JSON payload for request body fields
```

## get-case-details-by-id

Get Case Details

Retrieves detailed information for a case using its case or order number. The response includes the current status, contacts, notes, attachments, related products and other case-specific details.

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-case-details-by-id [flags]
```

**Options**

```
      --id string        Case or Order Number. (required)
      --request string   JSON payload for request body fields
```

## get-email-details-by-case-number

Get email details by email ID and case number

This endpoint is deprecated. This method retrieves email details by email ID and case number. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-email-details-by-case-number [flags]
```

**Options**

```
      --case-number string   Case Number. (required)
      --email-id string      Email ID. (required)
      --request string       JSON payload for request body fields
```

## get-ticket-code-request-schema

Get Request Schema And Example By Ticket Code

Retrieves the request payload schema and a sample request for the specified ticket code. The response defines the fields, required values, data types, and validation constraints applicable to creating a case with the selected ticket code. The available fields, required fields, validation rules, and example values may vary depending on the ticket code. The sample request is illustrative and intended as a reference; it may differ for other ticket codes.

Use --request flag to provide optional JSON payload fields.

```
equinix support case get-ticket-code-request-schema [flags]
```

**Options**

```
      --code string      The ticket code to retrieve the request payload schema and sample request payload. See GET /support/v2/tickets/codes for the list of available ticket codes. (required)
      --request string   JSON payload for request body fields
```

## list-ticket-codes

Get Ticket Codes

Retrieves the ticket codes available to the authenticated user, including their classification, description, lifecycle status, and deprecation information. Use the `categories` parameter to optionally filter codes by product category. The response is paginated. Use the `limit` and `offset` query parameters to page through the results, or follow the `next` and `previous` links returned in the `pagination` object.

Use --request flag to provide optional JSON payload fields.

```
equinix support case list-ticket-codes [flags]
```

**Options**

```
      --categories string   categories field (JSON or string)
      --limit int           limit field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
```

## modify-case-by-id

Modify Case

Adds a note and optional attachments to an existing case. To include attachments, first upload each file with the [Attachments File](/api-catalog/attachmentsv1/#tag/Attachments/operation/createAttachment) endpoint, then reference the returned values in the `attachments` array: `attachmentId` maps to `id` and `attachmentName` maps to `name`. Do not set the `purpose` query parameter on the upload request; it is not used for support cases. Use this operation to provide additional information, updates, or supporting details related to the case.

Use --request flag to provide optional JSON payload fields.

```
equinix support case modify-case-by-id [flags]
```

**Options**

```
      --id string                                  Case or Order Number. (required)
      --modify-case-additional-properties string   modify-case-additional-properties (JSON)
      --modify-case-attachments string             File(s) attached to the case. e.g. picture of broken device, scanning of a bill or charge, etc... (JSON array)
      --modify-case-text string                    Enter any modification details/additional notes to the technician.
      --request string                             JSON payload for additional optional fields not exposed as flags
```

## modify-ticket-details-by-case-number

Modify a case by case number

This endpoint is deprecated. To add or update details for a case, please use the [Modify Case](#modify-case-by-id) endpoint to add or update details to a case. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case modify-ticket-details-by-case-number [flags]
```

**Options**

```
      --case-number string                         Case number. (required)
      --modify-case-additional-properties string   modify-case-additional-properties (JSON)
      --modify-case-attachments string             File(s) attached to the case. e.g. picture of broken device, scanning of a bill or charge, etc... (JSON array)
      --modify-case-text string                    Enter any modification details/additional notes to the technician.
      --request string                             JSON payload for additional optional fields not exposed as flags
```

## submit-case

Create case

Creates a new case using the specified ticket code and request details. To ensure a valid request, first use GET /support/v2/tickets/codes to identify the appropriate ticket code, then use GET /support/v2/tickets/codes/{code}/schema to retrieve the fields, required values, data types, and validation rules applicable to that ticket code. Build the request payload based on the returned request payload schema and submit it using this operation. The request schema is ticket code specific and should be treated as the source of truth for the payload structure.

Use --request flag to provide optional JSON payload fields.

```
equinix support case submit-case [flags]
```

**Options**

```
      --case-_-additional-properties string   case-_-additional-properties (JSON)
      --case-_-attachments string             Supporting files to attach in the case, such as a picture of a broken device. (JSON array)
      --case-_-code string                    Ticket code. See GET /support/v2/tickets/codes for the list of valid ticket codes, and GET /support/v2/tickets/codes/{code}/schema for the required fields for a given ticket code.
      --case-_-contacts string                List of persons who will be contacted for this case. (JSON array)
      --case-_-customer-reference-id string   Customer or external reference number.
      --case-_-description string             Description of the issue.
      --case-_-details string                 Additional details or requirements for case resolution. The shape depends on the ticket code — see GET /support/v2/tickets/codes/{code}/schema for the fields applicable to a given code. (JSON)
      --case-_-primary-id string              Primary reference identifier.
      --case-_-secondary-id string            Secondary reference identifier.
      --request string                        JSON payload for additional optional fields not exposed as flags
```

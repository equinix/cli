# equinix fabric loas

Manage loas resources

Commands for managing loas resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-loa](#create-loa) | Create Loa |
| [create-loa-note-by-loa-id](#create-loa-note-by-loa-id) | Create Loa Note |
| [get-loa-actions-by-uuid](#get-loa-actions-by-uuid) | Get Loa Action by Action ID |
| [get-loa-by-uuid](#get-loa-by-uuid) | Get Loa |
| [get-loa-consumers-by-loa-id](#get-loa-consumers-by-loa-id) | Get Loa Consumers |
| [get-loa-notes-by-uuid](#get-loa-notes-by-uuid) | Get Loa Notes |
| [perform-loa-action](#perform-loa-action) | Create LOA Action |
| [search-loa](#search-loa) | Search Loas |
| [search-loa-action](#search-loa-action) | Search Loa Actions |
| [update-loa-by-uuid](#update-loa-by-uuid) | Update Loa |

## create-loa

Create Loa

The API provides capability to create a new Loa

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas create-loa [flags]
```

**Options**

```
      --create-loa-issue-loa-additional-properties string       create-loa-issue-loa-additional-properties (JSON)
      --create-loa-issue-loa-authorized-product-type string     create-loa-issue-loa-authorized-product-type
      --create-loa-issue-loa-demarcation-point string           create-loa-issue-loa-demarcation-point (JSON)
      --create-loa-issue-loa-description string                 Additional context about this LOA.
      --create-loa-issue-loa-expiration-date-time string        create-loa-issue-loa-expiration-date-time (JSON)
      --create-loa-issue-loa-name string                        A short, descriptive name for this LOA.
      --create-loa-issue-loa-requestor string                   create-loa-issue-loa-requestor (JSON)
      --create-loa-issue-loa-type string                        create-loa-issue-loa-type
      --create-loa-request-loa-additional-properties string     create-loa-request-loa-additional-properties (JSON)
      --create-loa-request-loa-authorized-product-type string   create-loa-request-loa-authorized-product-type
      --create-loa-request-loa-description string               Additional context about this LOA.
      --create-loa-request-loa-issuer string                    create-loa-request-loa-issuer (JSON)
      --create-loa-request-loa-location string                  create-loa-request-loa-location (JSON)
      --create-loa-request-loa-name string                      A short, descriptive name for this LOA.
      --create-loa-request-loa-type string                      create-loa-request-loa-type
      --request string                                          JSON payload for additional optional fields not exposed as flags
```

## create-loa-note-by-loa-id

Create Loa Note

The API provides capability to create Loa note by Loa ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas create-loa-note-by-loa-id [flags]
```

**Options**

```
      --create-loa-note-additional-properties string   create-loa-note-additional-properties (JSON)
      --create-loa-note-comments string                The note content to add to this LOA. Notes are visible to both the issuer and requestor organizations. Use notes to communicate updates, clarifications, or additional context about the LOA.
      --loa-id string                                  Loa UUID (required)
      --request string                                 JSON payload for additional optional fields not exposed as flags
```

## get-loa-actions-by-uuid

Get Loa Action by Action ID

This API provides capability to fetch action details

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas get-loa-actions-by-uuid [flags]
```

**Options**

```
      --action-id string   Action UUID (required)
      --loa-id string      Loa UUID (required)
      --request string     JSON payload for request body fields
```

## get-loa-by-uuid

Get Loa

The API provides capability to get Loa details by Loa ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas get-loa-by-uuid [flags]
```

**Options**

```
      --loa-id string    Loa UUID (required)
      --request string   JSON payload for request body fields
```

## get-loa-consumers-by-loa-id

Get Loa Consumers

The API provides capability to get Loa consumers by Loa ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas get-loa-consumers-by-loa-id [flags]
```

**Options**

```
      --loa-id string    Loa UUID (required)
      --request string   JSON payload for request body fields
```

## get-loa-notes-by-uuid

Get Loa Notes

The API provides capability to get Loa notes by Loa ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas get-loa-notes-by-uuid [flags]
```

**Options**

```
      --loa-id string    Loa UUID (required)
      --request string   JSON payload for request body fields
```

## perform-loa-action

Create LOA Action

The API provides capability to perform actions on Loa

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas perform-loa-action [flags]
```

**Options**

```
      --loa-action-request-additional-properties string        loa-action-request-additional-properties (JSON)
      --loa-action-request-data-additional-properties string   loa-action-request-data-additional-properties (JSON)
      --loa-action-request-data-demarcation-point string       loa-action-request-data-demarcation-point (JSON)
      --loa-action-request-data-expiration-date-time string    loa-action-request-data-expiration-date-time (JSON)
      --loa-action-request-data-portal-url string              Portal URL for the LOA to either accept from requestor <br> or authorize from the issuer.
      --loa-action-request-type string                         loa-action-request-type
      --loa-id string                                          Loa UUID (required)
      --request string                                         JSON payload for additional optional fields not exposed as flags
```

## search-loa

Search Loas

The API provides capability to get list of user's Loa using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas search-loa [flags]
```

**Options**

```
      --loa-search-request-additional-properties string              loa-search-request-additional-properties (JSON)
      --loa-search-request-filter-additional-properties string       loa-search-request-filter-additional-properties (JSON)
      --loa-search-request-filter-and string                         loa-search-request-filter-and (JSON array)
      --loa-search-request-pagination-additional-properties string   loa-search-request-pagination-additional-properties (JSON)
      --loa-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --loa-search-request-pagination-offset int                     Index of the first element.
      --loa-search-request-sort string                               loa-search-request-sort (JSON array)
      --request string                                               JSON payload for additional optional fields not exposed as flags
```

## search-loa-action

Search Loa Actions

The API provides capability to get list of user's Loa Actions using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas search-loa-action [flags]
```

**Options**

```
      --loa-action-search-request-additional-properties string              loa-action-search-request-additional-properties (JSON)
      --loa-action-search-request-filter-additional-properties string       loa-action-search-request-filter-additional-properties (JSON)
      --loa-action-search-request-filter-and string                         loa-action-search-request-filter-and (JSON array)
      --loa-action-search-request-pagination-additional-properties string   loa-action-search-request-pagination-additional-properties (JSON)
      --loa-action-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --loa-action-search-request-pagination-offset int                     Index of the first element.
      --loa-action-search-request-sort string                               loa-action-search-request-sort (JSON array)
      --loa-id string                                                       Loa UUID (required)
      --request string                                                      JSON payload for additional optional fields not exposed as flags
```

## update-loa-by-uuid

Update Loa

The API provides capability to update Loa details by Loa ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric loas update-loa-by-uuid [flags]
```

**Options**

```
      --loa-id string                  Loa UUID (required)
      --loa-replace-operation string   loa-replace-operation field (JSON or string)
      --request string                 JSON payload for additional optional fields not exposed as flags
```

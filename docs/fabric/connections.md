# equinix fabric connections

Manage connections resources

Commands for managing connections resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-connection](#create-connection) | Create Connection |
| [create-connection-action](#create-connection-action) | Create Connection Action |
| [delete-connection-by-uuid](#delete-connection-by-uuid) | Delete Connection by ID |
| [get-connection-by-uuid](#get-connection-by-uuid) | Get Connection by ID |
| [search-connections](#search-connections) | Search Connections |
| [update-connection-by-uuid](#update-connection-by-uuid) | Update Connection by ID |
| [validate-connections](#validate-connections) | Validate Connection |

## create-connection

Create Connection

This API provides capability to create user's virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections create-connection [flags]
```

**Options**

```
      --connection-post-request-a-side-access-point string                              connection-post-request-a-side-access-point (JSON)
      --connection-post-request-a-side-additional-info string                           Any additional information, which is not part of connection metadata or configuration (JSON array)
      --connection-post-request-a-side-additional-properties string                     connection-post-request-a-side-additional-properties (JSON)
      --connection-post-request-a-side-service-token string                             connection-post-request-a-side-service-token (JSON)
      --connection-post-request-additional-info string                                  Connection additional information (JSON array)
      --connection-post-request-additional-properties string                            connection-post-request-additional-properties (JSON)
      --connection-post-request-bandwidth int                                           Connection bandwidth in Mbps
      --connection-post-request-geo-scope string                                        connection-post-request-geo-scope
      --connection-post-request-marketplace-subscription-additional-properties string   connection-post-request-marketplace-subscription-additional-properties (JSON)
      --connection-post-request-marketplace-subscription-href string                    Marketplace Subscription URI
      --connection-post-request-marketplace-subscription-type string                    connection-post-request-marketplace-subscription-type
      --connection-post-request-marketplace-subscription-uuid string                    Equinix-assigned Marketplace Subscription identifier
      --connection-post-request-name string                                             Customer-provided connection name
      --connection-post-request-notifications string                                    Preferences for notifications on connection configuration or status changes (JSON array)
      --connection-post-request-order-additional-properties string                      connection-post-request-order-additional-properties (JSON)
      --connection-post-request-order-billing-tier string                               Billing tier for connection bandwidth
      --connection-post-request-order-contracted-bandwidth int                          Contracted bandwidth
      --connection-post-request-order-customer-reference-number string                  Customer reference number
      --connection-post-request-order-order-id string                                   Order Identification
      --connection-post-request-order-order-number string                               Order Reference Number
      --connection-post-request-order-purchase-order-number string                      Purchase order number
      --connection-post-request-order-term-length int                                   Term length in months, valid values are 1, 12, 24, 36, 60 where 1 is the default value (for on-demand case).
      --connection-post-request-project-additional-properties string                    connection-post-request-project-additional-properties (JSON)
      --connection-post-request-project-project-id string                               Subscriber-assigned project ID
      --connection-post-request-redundancy-additional-properties string                 connection-post-request-redundancy-additional-properties (JSON)
      --connection-post-request-redundancy-description string                           Customer-provided description for the redundancy group
      --connection-post-request-redundancy-group string                                 Redundancy group identifier (UUID of primary connection)
      --connection-post-request-redundancy-name string                                  Customer-provided name for the redundancy group
      --connection-post-request-redundancy-priority string                              connection-post-request-redundancy-priority
      --connection-post-request-type string                                             connection-post-request-type
      --connection-post-request-z-side-access-point string                              connection-post-request-z-side-access-point (JSON)
      --connection-post-request-z-side-additional-info string                           Any additional information, which is not part of connection metadata or configuration (JSON array)
      --connection-post-request-z-side-additional-properties string                     connection-post-request-z-side-additional-properties (JSON)
      --connection-post-request-z-side-service-token string                             connection-post-request-z-side-service-token (JSON)
      --dry-run[=true|false]                                                            dry-run field
      --request string                                                                  JSON payload for additional optional fields not exposed as flags
```

## create-connection-action

Create Connection Action

This API provides capability to accept/reject user's virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections create-connection-action [flags]
```

**Options**

```
      --connection-action-request-additional-properties string        connection-action-request-additional-properties (JSON)
      --connection-action-request-data-additional-properties string   connection-action-request-data-additional-properties (JSON)
      --connection-action-request-data-operation string               connection-action-request-data-operation (JSON)
      --connection-action-request-data-provider-bandwidth int         Authorization key bandwidth in Mbps
      --connection-action-request-data-z-side string                  connection-action-request-data-z-side (JSON)
      --connection-action-request-description string                  Connection rejection reason detail
      --connection-action-request-type string                         connection-action-request-type
      --connection-id string                                          Connection Id (required)
      --request string                                                JSON payload for additional optional fields not exposed as flags
```

## delete-connection-by-uuid

Delete Connection by ID

Delete Connection by ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections delete-connection-by-uuid [flags]
```

**Options**

```
      --connection-id string   Connection UUID (required)
      --request string         JSON payload for request body fields
```

## get-connection-by-uuid

Get Connection by ID

The API provides capability to get user's virtual connection details (Service Tokens, Access Points, Link Protocols, etc) by it's connection ID (UUID)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections get-connection-by-uuid [flags]
```

**Options**

```
      --connection-id string   Connection Id (required)
      --direction string       direction field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## search-connections

Search Connections

The API provides capability to get list of user's virtual connections using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections search-connections [flags]
```

**Options**

```
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --search-request-additional-properties string              search-request-additional-properties (JSON)
      --search-request-filter-additional-properties string       search-request-filter-additional-properties (JSON)
      --search-request-filter-and string                         search-request-filter-and (JSON array)
      --search-request-filter-operator string                    search-request-filter-operator
      --search-request-filter-or string                          search-request-filter-or (JSON array)
      --search-request-filter-property string                    search-request-filter-property
      --search-request-filter-values string                      search-request-filter-values (JSON array)
      --search-request-pagination-additional-properties string   search-request-pagination-additional-properties (JSON)
      --search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --search-request-pagination-offset int                     Index of the first element.
      --search-request-sort string                               search-request-sort (JSON array)
```

## update-connection-by-uuid

Update Connection by ID

Update Connection by ID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections update-connection-by-uuid [flags]
```

**Options**

```
      --connection-change-operation string   connection-change-operation field (JSON or string)
      --connection-id string                 Connection Id (required)
      --dry-run[=true|false]                 dry-run field
      --request string                       JSON payload for additional optional fields not exposed as flags
```

## validate-connections

Validate Connection

This API provides capability to validate by auth key

Use --request flag to provide optional JSON payload fields.

```
equinix fabric connections validate-connections [flags]
```

**Options**

```
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --validate-request-additional-properties string          validate-request-additional-properties (JSON)
      --validate-request-filter-additional-properties string   validate-request-filter-additional-properties (JSON)
      --validate-request-filter-and string                     validate-request-filter-and (JSON array)
```

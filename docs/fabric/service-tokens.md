# equinix fabric service-tokens

Manage service-tokens resources

Commands for managing service-tokens resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-service-token](#create-service-token) | Create Service Token |
| [create-service-token-action](#create-service-token-action) | Create Service Token Action |
| [delete-service-token-by-uuid](#delete-service-token-by-uuid) | Delete Service Token by ID |
| [get-service-token-by-uuid](#get-service-token-by-uuid) | Get Service Token by ID |
| [get-service-tokens](#get-service-tokens) | Get Service Tokens |
| [search-service-tokens](#search-service-tokens) | Search Service Tokens |
| [update-service-token-by-uuid](#update-service-token-by-uuid) | Update Token By ID |

## create-service-token

Create Service Token

Create Service Tokens generates Equinix Fabric™ service tokens. These tokens authorize users to access protected resources and services.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens create-service-token [flags]
```

**Options**

```
      --dry-run[=true|false]                                            dry-run field
      --request string                                                  JSON payload for additional optional fields not exposed as flags
      --service-token-account-account-name string                       Account name
      --service-token-account-account-number int                        Account number
      --service-token-account-additional-properties string              service-token-account-additional-properties (JSON)
      --service-token-account-global-cust-id string                     Account name
                                                                        Deprecated
      --service-token-account-global-org-id string                      Global organization identifier
      --service-token-account-global-organization-name string           Global organization name
      --service-token-account-org-id int                                Customer organization identifier
      --service-token-account-organization-name string                  Customer organization name
      --service-token-account-reseller-account-name string              Reseller account name
      --service-token-account-reseller-account-number int               Reseller account number
      --service-token-account-reseller-org-id int                       Reseller customer organization identifier
      --service-token-account-reseller-ucm-id string                    Reseller account ucmId
      --service-token-account-ucm-id string                             Account ucmId
      --service-token-additional-properties string                      service-token-additional-properties (JSON)
      --service-token-changelog-additional-properties string            service-token-changelog-additional-properties (JSON)
      --service-token-changelog-created-by string                       Created by User Key
      --service-token-changelog-created-by-email string                 Created by User Email Address
      --service-token-changelog-created-by-full-name string             Created by User Full Name
      --service-token-changelog-created-date-time string                service-token-changelog-created-date-time (JSON)
      --service-token-changelog-deleted-by string                       Deleted by User Key
      --service-token-changelog-deleted-by-email string                 Deleted by User Email Address
      --service-token-changelog-deleted-by-full-name string             Deleted by User Full Name
      --service-token-changelog-deleted-date-time string                service-token-changelog-deleted-date-time (JSON)
      --service-token-changelog-updated-by string                       Updated by User Key
      --service-token-changelog-updated-by-email string                 Updated by User Email Address
      --service-token-changelog-updated-by-full-name string             Updated by User Full Name
      --service-token-changelog-updated-date-time string                service-token-changelog-updated-date-time (JSON)
      --service-token-connection-a-side string                          service-token-connection-a-side (JSON)
      --service-token-connection-additional-properties string           service-token-connection-additional-properties (JSON)
      --service-token-connection-allow-custom-bandwidth[=true|false]    Allow custom bandwidth value
      --service-token-connection-allow-remote-connection[=true|false]   Authorization to connect remotely
      --service-token-connection-bandwidth-limit int                    Connection bandwidth limit in Mbps
      --service-token-connection-href string                            An absolute URL that is the subject of the link's context.
      --service-token-connection-supported-bandwidths string            List of permitted bandwidths. (JSON array)
      --service-token-connection-type string                            service-token-connection-type
      --service-token-connection-uuid string                            Equinix-assigned connection identifier
      --service-token-connection-z-side string                          service-token-connection-z-side (JSON)
      --service-token-description string                                Customer-provided service token description
      --service-token-expiry int                                        Deprecated
      --service-token-href string                                       An absolute URL that is the subject of the link's context.
      --service-token-issuer-side string                                information about token side
                                                                        Deprecated
      --service-token-name string                                       Customer-provided service token name
      --service-token-notifications string                              Service token related notifications (JSON array)
      --service-token-project-additional-properties string              service-token-project-additional-properties (JSON)
      --service-token-project-project-id string                         Subscriber-assigned project ID
      --service-token-state string                                      service-token-state
      --service-token-type string                                       service-token-type
      --service-token-uuid string                                       Equinix-assigned service token identifier
```

## create-service-token-action

Create Service Token Action

This API provides capability to accept/reject user's servicetokens

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens create-service-token-action [flags]
```

**Options**

```
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --service-token-action-request-additional-properties string   service-token-action-request-additional-properties (JSON)
      --service-token-action-request-type string                    service-token-action-request-type
      --service-token-id string                                     Service Token UUID (required)
```

## delete-service-token-by-uuid

Delete Service Token by ID

Delete Service Tokens removes an Equinix Fabric service token corresponding to the specified uuid which are in INACTIVE state

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens delete-service-token-by-uuid [flags]
```

**Options**

```
      --request string            JSON payload for request body fields
      --service-token-id string   Service Token UUID (required)
```

## get-service-token-by-uuid

Get Service Token by ID

Get Specified Service Tokens uses the uuid of an Equinix Fabric service token to return details about the token's type, state, location, bandwidth, and other key properties.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens get-service-token-by-uuid [flags]
```

**Options**

```
      --request string            JSON payload for request body fields
      --service-token-id string   Service Token UUID (required)
```

## get-service-tokens

Get Service Tokens

Get All ServiceTokens creates a list of all Equinix Fabric service tokens associated with the subscriber's account.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens get-service-tokens [flags]
```

**Options**

```
      --limit float      limit field
      --offset float     offset field
      --request string   JSON payload for additional optional fields not exposed as flags
```

## search-service-tokens

Search Service Tokens

The API provides capability to get list of user's servicetokens using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens search-service-tokens [flags]
```

**Options**

```
      --limit float                                                            limit field
      --offset float                                                           offset field
      --request string                                                         JSON payload for additional optional fields not exposed as flags
      --service-token-search-request-additional-properties string              service-token-search-request-additional-properties (JSON)
      --service-token-search-request-filter-additional-properties string       service-token-search-request-filter-additional-properties (JSON)
      --service-token-search-request-filter-and string                         service-token-search-request-filter-and (JSON array)
      --service-token-search-request-filter-operator string                    service-token-search-request-filter-operator
      --service-token-search-request-filter-or string                          service-token-search-request-filter-or (JSON array)
      --service-token-search-request-filter-property string                    service-token-search-request-filter-property
      --service-token-search-request-filter-values string                      service-token-search-request-filter-values (JSON array)
      --service-token-search-request-pagination-additional-properties string   service-token-search-request-pagination-additional-properties (JSON)
      --service-token-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --service-token-search-request-pagination-offset int                     Index of the first element.
```

## update-service-token-by-uuid

Update Token By ID

This API provides capability to update user's Service Token

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens update-service-token-by-uuid [flags]
```

**Options**

```
      --dry-run[=true|false]                    dry-run field
      --request string                          JSON payload for additional optional fields not exposed as flags
      --service-token-change-operation string   service-token-change-operation field (JSON or string)
      --service-token-id string                 Service Token UUID (required)
```

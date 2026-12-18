# equinix fabric internet-access-services

Manage internet-access-services resources

Commands for managing internet-access-services resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-eia-service](#create-eia-service) | Create Internet Access Service |
| [delete-eia-service](#delete-eia-service) | Delete Internet Access Service by ID |
| [get-eia-service](#get-eia-service) | Get Internet Access Service by ID |
| [patch-eia-service](#patch-eia-service) | Update Internet Access Service by ID |
| [search-eia-services](#search-eia-services) | Search Internet Access Services |

## create-eia-service

Create Internet Access Service

Creates Internet Access Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-access-services create-eia-service [flags]
```

**Options**

```
      --internet-access-post-request-account-account-number string                   Account number
      --internet-access-post-request-account-additional-properties string            internet-access-post-request-account-additional-properties (JSON)
      --internet-access-post-request-account-href string                             Account URL path
      --internet-access-post-request-additional-properties string                    internet-access-post-request-additional-properties (JSON)
      --internet-access-post-request-bandwidth int                                   Bandwidth of the service
      --internet-access-post-request-bandwidth-commit int                            Minimum bandwidth commit for burst billing variant of the service
      --internet-access-post-request-billing-additional-properties string            internet-access-post-request-billing-additional-properties (JSON)
      --internet-access-post-request-billing-type string                             internet-access-post-request-billing-type
      --internet-access-post-request-name string                                     The name of the EIA Service
      --internet-access-post-request-order-additional-properties string              internet-access-post-request-order-additional-properties (JSON)
      --internet-access-post-request-order-order-line string                         internet-access-post-request-order-order-line (JSON)
      --internet-access-post-request-order-order-number string                       internet-access-post-request-order-order-number (JSON)
      --internet-access-post-request-order-purchase-order-number string              internet-access-post-request-order-purchase-order-number (JSON)
      --internet-access-post-request-project-additional-properties string            internet-access-post-request-project-additional-properties (JSON)
      --internet-access-post-request-project-project-id string                       Subscriber-assigned project ID
      --internet-access-post-request-routing-protocol-additional-properties string   internet-access-post-request-routing-protocol-additional-properties (JSON)
      --internet-access-post-request-routing-protocol-customer-routes string         internet-access-post-request-routing-protocol-customer-routes (JSON array)
      --internet-access-post-request-routing-protocol-type string                    internet-access-post-request-routing-protocol-type
      --internet-access-post-request-type string                                     internet-access-post-request-type
      --request string                                                               JSON payload for additional optional fields not exposed as flags
```

## delete-eia-service

Delete Internet Access Service by ID

Delete Internet Access Service by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-access-services delete-eia-service [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the EIA Service (required)
```

## get-eia-service

Get Internet Access Service by ID

Retrieve Internet Access Service by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-access-services get-eia-service [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the EIA Service (required)
```

## patch-eia-service

Update Internet Access Service by ID

Patch Internet Access Service by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-access-services patch-eia-service [flags]
```

**Options**

```
      --internet-access-patch-operation-update string   internet-access-patch-operation-update field (JSON or string)
      --request string                                  JSON payload for additional optional fields not exposed as flags
      --uuid string                                     UUID of the EIA Service (required)
```

## search-eia-services

Search Internet Access Services

Search for Internet Access Services

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-access-services search-eia-services [flags]
```

**Options**

```
      --internet-access-search-request-additional-properties string              internet-access-search-request-additional-properties (JSON)
      --internet-access-search-request-filter-additional-properties string       internet-access-search-request-filter-additional-properties (JSON)
      --internet-access-search-request-filter-and string                         internet-access-search-request-filter-and (JSON array)
      --internet-access-search-request-filter-operator string                    internet-access-search-request-filter-operator
      --internet-access-search-request-filter-or string                          internet-access-search-request-filter-or (JSON array)
      --internet-access-search-request-filter-property string                    internet-access-search-request-filter-property
      --internet-access-search-request-filter-values string                      internet-access-search-request-filter-values (JSON array)
      --internet-access-search-request-pagination-additional-properties string   internet-access-search-request-pagination-additional-properties (JSON)
      --internet-access-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --internet-access-search-request-pagination-offset int                     Index of the first element.
      --internet-access-search-request-sort string                               internet-access-search-request-sort (JSON array)
      --request string                                                           JSON payload for additional optional fields not exposed as flags
```

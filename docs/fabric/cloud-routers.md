# equinix fabric cloud-routers

Manage cloud-routers resources

Commands for managing cloud-routers resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-cloud-router](#create-cloud-router) | Create Router |
| [create-cloud-router-action](#create-cloud-router-action) | Create Route Table Action |
| [create-cloud-router-command](#create-cloud-router-command) | Create Command |
| [delete-cloud-router-by-uuid](#delete-cloud-router-by-uuid) | Delete Router |
| [delete-cloud-router-command-by-uuid](#delete-cloud-router-command-by-uuid) | Delete Command |
| [get-all-cloud-router-commands](#get-all-cloud-router-commands) | Get Commands |
| [get-cloud-router-actions](#get-cloud-router-actions) | Get Route Table Actions |
| [get-cloud-router-actions-by-uuid](#get-cloud-router-actions-by-uuid) | Get Route Table Action by ID |
| [get-cloud-router-by-uuid](#get-cloud-router-by-uuid) | Get Router |
| [get-cloud-router-command](#get-cloud-router-command) | Get Command |
| [search-cloud-router-commands](#search-cloud-router-commands) | Search Commands |
| [search-cloud-router-routes](#search-cloud-router-routes) | Search Route Tables |
| [search-cloud-routers](#search-cloud-routers) | Search Routers |
| [search-connection-advertised-routes](#search-connection-advertised-routes) | Search Advertised Routes |
| [search-connection-received-routes](#search-connection-received-routes) | Search Received Routes |
| [search-router-actions](#search-router-actions) | Search Route Table Actions |
| [update-cloud-router-by-uuid](#update-cloud-router-by-uuid) | Update Router |

## create-cloud-router

Create Router

This API provides capability to create user's Cloud Router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers create-cloud-router [flags]
```

**Options**

```
      --cloud-router-post-request-account-account-name string                             Account name
      --cloud-router-post-request-account-account-number int                              Account number
      --cloud-router-post-request-account-additional-properties string                    cloud-router-post-request-account-additional-properties (JSON)
      --cloud-router-post-request-account-global-cust-id string                           Account name
                                                                                          Deprecated
      --cloud-router-post-request-account-global-org-id string                            Global organization identifier
      --cloud-router-post-request-account-global-organization-name string                 Global organization name
      --cloud-router-post-request-account-org-id int                                      Customer organization identifier
      --cloud-router-post-request-account-organization-name string                        Customer organization name
      --cloud-router-post-request-account-reseller-account-name string                    Reseller account name
      --cloud-router-post-request-account-reseller-account-number int                     Reseller account number
      --cloud-router-post-request-account-reseller-org-id int                             Reseller customer organization identifier
      --cloud-router-post-request-account-reseller-ucm-id string                          Reseller account ucmId
      --cloud-router-post-request-account-ucm-id string                                   Account ucmId
      --cloud-router-post-request-additional-properties string                            cloud-router-post-request-additional-properties (JSON)
      --cloud-router-post-request-location-additional-properties string                   cloud-router-post-request-location-additional-properties (JSON)
      --cloud-router-post-request-location-metro-code string                              cloud-router-post-request-location-metro-code
      --cloud-router-post-request-location-metro-href string                              The Canonical URL at which the resource resides.
      --cloud-router-post-request-location-metro-name string                              cloud-router-post-request-location-metro-name
      --cloud-router-post-request-location-region string                                  cloud-router-post-request-location-region
      --cloud-router-post-request-marketplace-subscription-additional-properties string   cloud-router-post-request-marketplace-subscription-additional-properties (JSON)
      --cloud-router-post-request-marketplace-subscription-href string                    Marketplace Subscription URI
      --cloud-router-post-request-marketplace-subscription-type string                    cloud-router-post-request-marketplace-subscription-type
      --cloud-router-post-request-marketplace-subscription-uuid string                    Equinix-assigned Marketplace Subscription identifier
      --cloud-router-post-request-name string                                             Customer-provided Cloud Router name
      --cloud-router-post-request-notifications string                                    Preferences for notifications on connection configuration or status changes (JSON array)
      --cloud-router-post-request-order-additional-properties string                      cloud-router-post-request-order-additional-properties (JSON)
      --cloud-router-post-request-order-billing-tier string                               Billing tier for connection bandwidth
      --cloud-router-post-request-order-contracted-bandwidth int                          Contracted bandwidth
      --cloud-router-post-request-order-customer-reference-number string                  Customer reference number
      --cloud-router-post-request-order-order-id string                                   Order Identification
      --cloud-router-post-request-order-order-number string                               Order Reference Number
      --cloud-router-post-request-order-purchase-order-number string                      Purchase order number
      --cloud-router-post-request-order-term-length int                                   Term length in months, valid values are 1, 12, 24, 36, 60 where 1 is the default value (for on-demand case).
      --cloud-router-post-request-package-additional-properties string                    cloud-router-post-request-package-additional-properties (JSON)
      --cloud-router-post-request-package-code string                                     cloud-router-post-request-package-code
      --cloud-router-post-request-package-href string                                     Fabric Cloud Router URI
      --cloud-router-post-request-package-type string                                     cloud-router-post-request-package-type
      --cloud-router-post-request-project-additional-properties string                    cloud-router-post-request-project-additional-properties (JSON)
      --cloud-router-post-request-project-project-id string                               Subscriber-assigned project ID
      --cloud-router-post-request-type string                                             cloud-router-post-request-type
      --dry-run[=true|false]                                                              dry-run field
      --request string                                                                    JSON payload for additional optional fields not exposed as flags
```

## create-cloud-router-action

Create Route Table Action

This API provides capability to refresh route table and bgp session summary information

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers create-cloud-router-action [flags]
```

**Options**

```
      --cloud-router-action-request-additional-properties string              cloud-router-action-request-additional-properties (JSON)
      --cloud-router-action-request-connection-additional-properties string   cloud-router-action-request-connection-additional-properties (JSON)
      --cloud-router-action-request-connection-href string                    cloud-router-action-request-connection-href
      --cloud-router-action-request-connection-operation string               cloud-router-action-request-connection-operation (JSON)
      --cloud-router-action-request-connection-type string                    cloud-router-action-request-connection-type
      --cloud-router-action-request-connection-uuid string                    Connection UUID
      --cloud-router-action-request-type string                               cloud-router-action-request-type
      --request string                                                        JSON payload for additional optional fields not exposed as flags
      --router-id string                                                      Router UUID (required)
```

## create-cloud-router-command

Create Command

This API provides capability to initiate Command

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers create-cloud-router-command [flags]
```

**Options**

```
      --cloud-router-command-post-request-additional-properties string           cloud-router-command-post-request-additional-properties (JSON)
      --cloud-router-command-post-request-description string                     Customer-provided Cloud Router Command description
      --cloud-router-command-post-request-name string                            Customer-provided Cloud Router Command name
      --cloud-router-command-post-request-project-additional-properties string   cloud-router-command-post-request-project-additional-properties (JSON)
      --cloud-router-command-post-request-project-project-id string              Subscriber-assigned project ID
      --cloud-router-command-post-request-request-additional-properties string   cloud-router-command-post-request-request-additional-properties (JSON)
      --cloud-router-command-post-request-request-data-bytes PING_COMMAND        Ping Command DataBytes.  This field is only applicable for commands of type PING_COMMAND.
      --cloud-router-command-post-request-request-destination string             Fabric Cloud Router Ping or Traceroute Command Destination
      --cloud-router-command-post-request-request-hops-max TRACEROUTE_COMMAND    Maximum number of hops for the traceroute command. This field is only applicable for commands of type TRACEROUTE_COMMAND.
      --cloud-router-command-post-request-request-probes TRACEROUTE_COMMAND      Number of probes for Fabric Cloud Router Traceroute Command. This field is only applicable for commands of type TRACEROUTE_COMMAND and is not configurable.
      --cloud-router-command-post-request-request-source-connection string       cloud-router-command-post-request-request-source-connection (JSON)
      --cloud-router-command-post-request-request-timeout PING_COMMAND           Timeout in seconds for Fabric Cloud Router Command:   - For PING_COMMAND: Packet timeout duration. The default value is 5.   - For `TRACEROUTE_COMMAND`: Probe timeout duration.     The default value is 2 and it is not configurable.
      --cloud-router-command-post-request-type string                            cloud-router-command-post-request-type
      --request string                                                           JSON payload for additional optional fields not exposed as flags
      --router-id string                                                         Router UUID (required)
```

## delete-cloud-router-by-uuid

Delete Router

This API provides capability to delete user's Cloud Router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers delete-cloud-router-by-uuid [flags]
```

**Options**

```
      --request string     JSON payload for request body fields
      --router-id string   Cloud Router UUID (required)
```

## delete-cloud-router-command-by-uuid

Delete Command

This API provides capability to delete command based on command Id

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers delete-cloud-router-command-by-uuid [flags]
```

**Options**

```
      --command-id string   Command UUID (required)
      --request string      JSON payload for request body fields
      --router-id string    Router UUID (required)
```

## get-all-cloud-router-commands

Get Commands

This API provides capability to fetch all commands

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers get-all-cloud-router-commands [flags]
```

**Options**

```
      --request string     JSON payload for request body fields
      --router-id string   Router UUID (required)
```

## get-cloud-router-actions

Get Route Table Actions

This API provides capability to fetch all actions for a given cloud router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers get-cloud-router-actions [flags]
```

**Options**

```
      --request string     JSON payload for additional optional fields not exposed as flags
      --router-id string   Router UUID (required)
      --state string       state field
```

## get-cloud-router-actions-by-uuid

Get Route Table Action by ID

This API provides capability to fetch action status

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers get-cloud-router-actions-by-uuid [flags]
```

**Options**

```
      --action-id string   Action UUID (required)
      --request string     JSON payload for additional optional fields not exposed as flags
      --router-id string   Router UUID (required)
      --state string       state field
```

## get-cloud-router-by-uuid

Get Router

This API provides capability to retrieve user's Cloud Router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers get-cloud-router-by-uuid [flags]
```

**Options**

```
      --request string     JSON payload for request body fields
      --router-id string   Cloud Router UUID (required)
```

## get-cloud-router-command

Get Command

This API provides capability to fetch command using command Id

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers get-cloud-router-command [flags]
```

**Options**

```
      --command-id string   Command UUID (required)
      --request string      JSON payload for request body fields
      --router-id string    Router UUID (required)
```

## search-cloud-router-commands

Search Commands

This API provides capability to search commands

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-cloud-router-commands [flags]
```

**Options**

```
      --cloud-router-command-search-request-additional-properties string              cloud-router-command-search-request-additional-properties (JSON)
      --cloud-router-command-search-request-filter-additional-properties string       cloud-router-command-search-request-filter-additional-properties (JSON)
      --cloud-router-command-search-request-filter-and string                         cloud-router-command-search-request-filter-and (JSON array)
      --cloud-router-command-search-request-pagination-additional-properties string   cloud-router-command-search-request-pagination-additional-properties (JSON)
      --cloud-router-command-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cloud-router-command-search-request-pagination-offset int                     Index of the first element.
      --cloud-router-command-search-request-sort string                               cloud-router-command-search-request-sort (JSON array)
      --request string                                                                JSON payload for additional optional fields not exposed as flags
      --router-id string                                                              Router UUID (required)
```

## search-cloud-router-routes

Search Route Tables

The API provides capability to get list of user's Fabric Cloud Router route table entries using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-cloud-router-routes [flags]
```

**Options**

```
      --request string                                                             JSON payload for additional optional fields not exposed as flags
      --route-table-entry-search-request-additional-properties string              route-table-entry-search-request-additional-properties (JSON)
      --route-table-entry-search-request-filter-additional-properties string       route-table-entry-search-request-filter-additional-properties (JSON)
      --route-table-entry-search-request-filter-and string                         route-table-entry-search-request-filter-and (JSON array)
      --route-table-entry-search-request-pagination-additional-properties string   route-table-entry-search-request-pagination-additional-properties (JSON)
      --route-table-entry-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --route-table-entry-search-request-pagination-offset int                     Index of the first element.
      --route-table-entry-search-request-sort string                               route-table-entry-search-request-sort (JSON array)
      --router-id string                                                           Router UUID (required)
```

## search-cloud-routers

Search Routers

The API provides capability to get list of user's Cloud Routers using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-cloud-routers [flags]
```

**Options**

```
      --cloud-router-search-request-additional-properties string              cloud-router-search-request-additional-properties (JSON)
      --cloud-router-search-request-filter-additional-properties string       cloud-router-search-request-filter-additional-properties (JSON)
      --cloud-router-search-request-filter-and string                         cloud-router-search-request-filter-and (JSON array)
      --cloud-router-search-request-filter-operator =                         Possible operators to use on filters:  * = - equal  * `!=` - not equal  * `>` - greater than  * `>=` - greater than or equal to  * `<` - less than  * `<=` - less than or equal to  * `[NOT] BETWEEN` - (not) between  * `[NOT] LIKE` - (not) like  * `[NOT] IN` - (not) in  * `ILIKE` - case-insensitive like
      --cloud-router-search-request-filter-or string                          cloud-router-search-request-filter-or (JSON array)
      --cloud-router-search-request-filter-property /project/projectId        Possible field names to use on filters:  * /project/projectId - project id (mandatory)  * `/name` - Fabric Cloud Router name  * `/uuid` - Fabric Cloud Router uuid  * `/state` - Fabric Cloud Router status  * `/location/metroCode` - Fabric Cloud Router metro code  * `/location/metroName` - Fabric Cloud Router metro name  * `/package/code` - Fabric Cloud Router package  * `/type` - Fabric Cloud Router type  * `/connectionsCount` - Fabric Cloud Router attached connections count  * `/changeLog/createdDateTime` - Fabric Cloud Router creation timestamp  * `/changeLog/updatedDateTime` - Fabric Cloud Router last updated timestamp  * `/changeLog/deletedDateTime` - Fabric Cloud Router deletion timestamp  * `/_*` - all-category search
      --cloud-router-search-request-filter-values string                      cloud-router-search-request-filter-values (JSON array)
      --cloud-router-search-request-pagination-additional-properties string   cloud-router-search-request-pagination-additional-properties (JSON)
      --cloud-router-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cloud-router-search-request-pagination-offset int                     Index of the first element.
      --cloud-router-search-request-sort string                               cloud-router-search-request-sort (JSON array)
      --request string                                                        JSON payload for additional optional fields not exposed as flags
```

## search-connection-advertised-routes

Search Advertised Routes

The API provides capability to get list of user's advertised routes using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-connection-advertised-routes [flags]
```

**Options**

```
      --connection-id string                                                      Connection Id (required)
      --connection-route-search-request-additional-properties string              connection-route-search-request-additional-properties (JSON)
      --connection-route-search-request-filter-additional-properties string       connection-route-search-request-filter-additional-properties (JSON)
      --connection-route-search-request-filter-and string                         connection-route-search-request-filter-and (JSON array)
      --connection-route-search-request-pagination-additional-properties string   connection-route-search-request-pagination-additional-properties (JSON)
      --connection-route-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --connection-route-search-request-pagination-offset int                     Index of the first element.
      --connection-route-search-request-sort string                               connection-route-search-request-sort (JSON array)
      --request string                                                            JSON payload for additional optional fields not exposed as flags
```

## search-connection-received-routes

Search Received Routes

The API provides capability to get list of received routes using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-connection-received-routes [flags]
```

**Options**

```
      --connection-id string                                                      Connection Id (required)
      --connection-route-search-request-additional-properties string              connection-route-search-request-additional-properties (JSON)
      --connection-route-search-request-filter-additional-properties string       connection-route-search-request-filter-additional-properties (JSON)
      --connection-route-search-request-filter-and string                         connection-route-search-request-filter-and (JSON array)
      --connection-route-search-request-pagination-additional-properties string   connection-route-search-request-pagination-additional-properties (JSON)
      --connection-route-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --connection-route-search-request-pagination-offset int                     Index of the first element.
      --connection-route-search-request-sort string                               connection-route-search-request-sort (JSON array)
      --request string                                                            JSON payload for additional optional fields not exposed as flags
```

## search-router-actions

Search Route Table Actions

This API provides capability to search route table actions for a given cloud router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers search-router-actions [flags]
```

**Options**

```
      --cloud-router-actions-search-request-additional-properties string              cloud-router-actions-search-request-additional-properties (JSON)
      --cloud-router-actions-search-request-filter-additional-properties string       cloud-router-actions-search-request-filter-additional-properties (JSON)
      --cloud-router-actions-search-request-filter-and string                         cloud-router-actions-search-request-filter-and (JSON array)
      --cloud-router-actions-search-request-pagination-additional-properties string   cloud-router-actions-search-request-pagination-additional-properties (JSON)
      --cloud-router-actions-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cloud-router-actions-search-request-pagination-offset int                     Index of the first element.
      --cloud-router-actions-search-request-sort string                               cloud-router-actions-search-request-sort (JSON array)
      --request string                                                                JSON payload for additional optional fields not exposed as flags
      --router-id string                                                              Router UUID (required)
```

## update-cloud-router-by-uuid

Update Router

This API provides capability to update user's Cloud Router

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-routers update-cloud-router-by-uuid [flags]
```

**Options**

```
      --cloud-router-change-operation string   cloud-router-change-operation field (JSON or string)
      --request string                         JSON payload for additional optional fields not exposed as flags
      --router-id string                       Cloud Router UUID (required)
```

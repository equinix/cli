# equinix fabric networks

Manage networks resources

Commands for managing networks resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-network](#create-network) | Create Network |
| [delete-network-by-uuid](#delete-network-by-uuid) | Delete Network By ID |
| [get-connections-by-network-uuid](#get-connections-by-network-uuid) | Get Connections |
| [get-network-by-uuid](#get-network-by-uuid) | Get Network By ID |
| [get-network-change-by-uuid](#get-network-change-by-uuid) | Get Change By ID |
| [get-network-changes](#get-network-changes) | Get Network Changes |
| [search-networks](#search-networks) | Search Networks |
| [update-network-by-uuid](#update-network-by-uuid) | Update Network By ID |

## create-network

Create Network

This API provides capability to create user's Fabric Network

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks create-network [flags]
```

**Options**

```
      --dry-run[=true|false]                                         dry-run field
      --network-post-request-additional-properties string            network-post-request-additional-properties (JSON)
      --network-post-request-location-additional-properties string   network-post-request-location-additional-properties (JSON)
      --network-post-request-location-ibx string                     Deprecated
      --network-post-request-location-metro-code string              network-post-request-location-metro-code
      --network-post-request-location-metro-href string              network-post-request-location-metro-href
      --network-post-request-location-metro-name string              network-post-request-location-metro-name
      --network-post-request-location-region string                  network-post-request-location-region
      --network-post-request-name string                             Customer-provided network name
      --network-post-request-notifications string                    Preferences for notifications on network configuration or status changes (JSON array)
      --network-post-request-project-additional-properties string    network-post-request-project-additional-properties (JSON)
      --network-post-request-project-project-id string               Subscriber-assigned project ID
      --network-post-request-scope string                            network-post-request-scope
      --network-post-request-type string                             network-post-request-type
      --request string                                               JSON payload for additional optional fields not exposed as flags
```

## delete-network-by-uuid

Delete Network By ID

This API provides capability to delete user's Fabric Network

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks delete-network-by-uuid [flags]
```

**Options**

```
      --network-id string   Network UUID (required)
      --request string      JSON payload for request body fields
```

## get-connections-by-network-uuid

Get Connections

The API provides capability to get list of user's Fabric Network connections

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks get-connections-by-network-uuid [flags]
```

**Options**

```
      --network-id string   Network UUID (required)
      --request string      JSON payload for request body fields
```

## get-network-by-uuid

Get Network By ID

This API provides capability to retrieve user's Fabric Network

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks get-network-by-uuid [flags]
```

**Options**

```
      --network-id string   Network UUID (required)
      --request string      JSON payload for request body fields
```

## get-network-change-by-uuid

Get Change By ID

This API provides capability to retrieve user's Fabric Network Change

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks get-network-change-by-uuid [flags]
```

**Options**

```
      --change-id string    Network Change UUID (required)
      --network-id string   Network UUID (required)
      --request string      JSON payload for request body fields
```

## get-network-changes

Get Network Changes

The API provides capability to get list of user's Fabric Network changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks get-network-changes [flags]
```

**Options**

```
      --network-id string   Network UUID (required)
      --request string      JSON payload for request body fields
```

## search-networks

Search Networks

The API provides capability to search user's Fabric Network using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks search-networks [flags]
```

**Options**

```
      --network-search-request-additional-properties string              network-search-request-additional-properties (JSON)
      --network-search-request-filter-additional-properties string       network-search-request-filter-additional-properties (JSON)
      --network-search-request-filter-and string                         network-search-request-filter-and (JSON array)
      --network-search-request-filter-operator string                    network-search-request-filter-operator
      --network-search-request-filter-or string                          network-search-request-filter-or (JSON array)
      --network-search-request-filter-property string                    network-search-request-filter-property
      --network-search-request-filter-values string                      network-search-request-filter-values (JSON array)
      --network-search-request-pagination-additional-properties string   network-search-request-pagination-additional-properties (JSON)
      --network-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --network-search-request-pagination-offset int                     Index of the first element.
      --network-search-request-sort string                               network-search-request-sort (JSON array)
      --request string                                                   JSON payload for additional optional fields not exposed as flags
```

## update-network-by-uuid

Update Network By ID

This API provides capability to update user's Fabric Network

Use --request flag to provide optional JSON payload fields.

```
equinix fabric networks update-network-by-uuid [flags]
```

**Options**

```
      --network-change-operation string   network-change-operation field (JSON or string)
      --network-id string                 Network UUID (required)
      --request string                    JSON payload for additional optional fields not exposed as flags
```

# equinix fabric streams

Manage streams resources

Commands for managing streams resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-streams](#create-streams) | Create Stream |
| [delete-stream-asset-by-uuid](#delete-stream-asset-by-uuid) | Detach Asset |
| [delete-stream-by-uuid](#delete-stream-by-uuid) | Delete Stream |
| [delete-stream-device](#delete-stream-device) | Detach Network Edge Device |
| [get-stream-asset-by-uuid](#get-stream-asset-by-uuid) | Get Asset |
| [get-stream-by-uuid](#get-stream-by-uuid) | Get Stream |
| [get-stream-device](#get-stream-device) | Get Network Edge Device |
| [get-streams](#get-streams) | Get Streams |
| [search-stream-assets](#search-stream-assets) | Search Stream Assets |
| [search-streams](#search-streams) | Search Streams |
| [update-stream-asset-by-uuid](#update-stream-asset-by-uuid) | Attach Asset |
| [update-stream-by-uuid](#update-stream-by-uuid) | Update Stream |
| [update-stream-device](#update-stream-device) | Attach Network Edge Device Interfaces |

## create-streams

Create Stream

This API provides capability to create user's stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams create-streams [flags]
```

**Options**

```
      --request string                                                JSON payload for additional optional fields not exposed as flags
      --stream-post-request-account-account-name string               Account name
      --stream-post-request-account-account-number int                Account number
      --stream-post-request-account-additional-properties string      stream-post-request-account-additional-properties (JSON)
      --stream-post-request-account-global-cust-id string             Account name
                                                                      Deprecated
      --stream-post-request-account-global-org-id string              Global organization identifier
      --stream-post-request-account-global-organization-name string   Global organization name
      --stream-post-request-account-org-id int                        Customer organization identifier
      --stream-post-request-account-organization-name string          Customer organization name
      --stream-post-request-account-reseller-account-name string      Reseller account name
      --stream-post-request-account-reseller-account-number int       Reseller account number
      --stream-post-request-account-reseller-org-id int               Reseller customer organization identifier
      --stream-post-request-account-reseller-ucm-id string            Reseller account ucmId
      --stream-post-request-account-ucm-id string                     Account ucmId
      --stream-post-request-additional-properties string              stream-post-request-additional-properties (JSON)
      --stream-post-request-description string                        Customer-provided stream description
      --stream-post-request-name string                               Customer-provided stream name
      --stream-post-request-notifications string                      Preferences for stream notifications. Optional; at most one entry, of type ALL, with up to 12 emails. Set at creation only. (JSON array)
      --stream-post-request-project-additional-properties string      stream-post-request-project-additional-properties (JSON)
      --stream-post-request-project-project-id string                 Subscriber-assigned project ID
      --stream-post-request-type string                               stream-post-request-type
```

## delete-stream-asset-by-uuid

Detach Asset

This API provides capability to detach an asset from a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams delete-stream-asset-by-uuid [flags]
```

**Options**

```
      --asset string       asset (required)
      --asset-id string    asset UUID (required)
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## delete-stream-by-uuid

Delete Stream

This API provides capability to delete user's stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams delete-stream-by-uuid [flags]
```

**Options**

```
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## delete-stream-device

Detach Network Edge Device

This API provides capability to detach a Network Edge Device and all of its interfaces from a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams delete-stream-device [flags]
```

**Options**

```
      --device-id string   Network Edge Device UUID (required)
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## get-stream-asset-by-uuid

Get Asset

This API provides capability to get user's assets attached to a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams get-stream-asset-by-uuid [flags]
```

**Options**

```
      --asset string       asset (required)
      --asset-id string    asset UUID (required)
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## get-stream-by-uuid

Get Stream

This API provides capability to get user's stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams get-stream-by-uuid [flags]
```

**Options**

```
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## get-stream-device

Get Network Edge Device

This API provides capability to get a Network Edge Device and its interfaces attached to a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams get-stream-device [flags]
```

**Options**

```
      --device-id string   Network Edge Device UUID (required)
      --request string     JSON payload for request body fields
      --stream-id string   Stream UUID (required)
```

## get-streams

Get Streams

This API provides capability to retrieve streams

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams get-streams [flags]
```

**Options**

```
      --limit int        limit field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
```

## search-stream-assets

Search Stream Assets

This API provides capability to search stream assets

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams search-stream-assets [flags]
```

**Options**

```
      --request string                                                        JSON payload for additional optional fields not exposed as flags
      --stream-asset-search-request-additional-properties string              stream-asset-search-request-additional-properties (JSON)
      --stream-asset-search-request-filter-additional-properties string       stream-asset-search-request-filter-additional-properties (JSON)
      --stream-asset-search-request-filter-and string                         stream-asset-search-request-filter-and (JSON array)
      --stream-asset-search-request-pagination-additional-properties string   stream-asset-search-request-pagination-additional-properties (JSON)
      --stream-asset-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --stream-asset-search-request-pagination-offset int                     Index of the first element.
      --stream-asset-search-request-sort string                               stream-asset-search-request-sort (JSON array)
```

## search-streams

Search Streams

This API provides capability to search streams

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams search-streams [flags]
```

**Options**

```
      --request string                                                  JSON payload for additional optional fields not exposed as flags
      --stream-search-request-additional-properties string              stream-search-request-additional-properties (JSON)
      --stream-search-request-filter-additional-properties string       stream-search-request-filter-additional-properties (JSON)
      --stream-search-request-filter-and string                         stream-search-request-filter-and (JSON array)
      --stream-search-request-pagination-additional-properties string   stream-search-request-pagination-additional-properties (JSON)
      --stream-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --stream-search-request-pagination-offset int                     Index of the first element.
      --stream-search-request-sort string                               stream-search-request-sort (JSON array)
```

## update-stream-asset-by-uuid

Attach Asset

This API provides capability to attach an asset to a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams update-stream-asset-by-uuid [flags]
```

**Options**

```
      --asset string                                            asset (required)
      --asset-id string                                         asset UUID (required)
      --request string                                          JSON payload for additional optional fields not exposed as flags
      --stream-asset-put-request-additional-properties string   stream-asset-put-request-additional-properties (JSON)
      --stream-asset-put-request-metrics-enabled[=true|false]   enable metric
      --stream-id string                                        Stream UUID (required)
```

## update-stream-by-uuid

Update Stream

This API provides capability to update user's stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams update-stream-by-uuid [flags]
```

**Options**

```
      --request string                                    JSON payload for additional optional fields not exposed as flags
      --stream-id string                                  Stream UUID (required)
      --stream-put-request-additional-properties string   stream-put-request-additional-properties (JSON)
      --stream-put-request-description string             Customer-provided stream description
      --stream-put-request-name string                    Customer-provided stream name
```

## update-stream-device

Attach Network Edge Device Interfaces

This API provides capability to attach a Network Edge Device and its interfaces to a stream. The provided interfaces list is the complete desired set: interfaces not in the list are detached, new interfaces are attached. An empty or absent interfaces list detaches all currently attached interfaces. metricsEnabled must be true when interfaces are provided.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams update-stream-device [flags]
```

**Options**

```
      --device-id string                                         Network Edge Device UUID (required)
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --stream-device-put-request-additional-properties string   stream-device-put-request-additional-properties (JSON)
      --stream-device-put-request-interfaces string              Complete desired set of Network Edge Device interfaces attached to the stream. Interfaces not in the list are detached; an empty or absent list detaches all interfaces. (JSON array)
      --stream-device-put-request-metrics-enabled[=true|false]   enable metric. Must be true when interfaces are provided
      --stream-id string                                         Stream UUID (required)
```

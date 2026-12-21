# equinix fabric stream-subscriptions

Manage stream-subscriptions resources

Commands for managing stream-subscriptions resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-stream-subscriptions](#create-stream-subscriptions) | Create Subscription |
| [delete-stream-subscription-by-uuid](#delete-stream-subscription-by-uuid) | Delete Subscription |
| [get-stream-subscription-by-uuid](#get-stream-subscription-by-uuid) | Get Subscription |
| [get-stream-subscriptions](#get-stream-subscriptions) | Get Subscriptions |
| [search-stream-subscriptions](#search-stream-subscriptions) | Search Stream Subscriptions |
| [update-stream-subscription-by-uuid](#update-stream-subscription-by-uuid) | Update Subscription |

## create-stream-subscriptions

Create Subscription

This API provides capability to create user's Stream Subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions create-stream-subscriptions [flags]
```

**Options**

```
      --request string                                                                  JSON payload for additional optional fields not exposed as flags
      --stream-id string                                                                Stream UUID (required)
      --stream-subscription-post-request-additional-properties string                   stream-subscription-post-request-additional-properties (JSON)
      --stream-subscription-post-request-description string                             Customer-provided stream subscription description
      --stream-subscription-post-request-enabled[=true|false]                           Stream subscription enabled status
      --stream-subscription-post-request-event-selector-additional-properties string    stream-subscription-post-request-event-selector-additional-properties (JSON)
      --stream-subscription-post-request-event-selector-except string                   stream-subscription-post-request-event-selector-except (JSON array)
      --stream-subscription-post-request-event-selector-include string                  stream-subscription-post-request-event-selector-include (JSON array)
      --stream-subscription-post-request-metric-selector-additional-properties string   stream-subscription-post-request-metric-selector-additional-properties (JSON)
      --stream-subscription-post-request-metric-selector-except string                  stream-subscription-post-request-metric-selector-except (JSON array)
      --stream-subscription-post-request-metric-selector-include string                 stream-subscription-post-request-metric-selector-include (JSON array)
      --stream-subscription-post-request-name string                                    Customer-provided stream subscription name
      --stream-subscription-post-request-sink-additional-properties string              stream-subscription-post-request-sink-additional-properties (JSON)
      --stream-subscription-post-request-sink-batch-enabled[=true|false]                batch mode on/off
      --stream-subscription-post-request-sink-batch-size-max int                        maximum batch size
      --stream-subscription-post-request-sink-batch-wait-time-max int                   maximum batch waiting time
      --stream-subscription-post-request-sink-credential string                         stream-subscription-post-request-sink-credential (JSON)
      --stream-subscription-post-request-sink-host string                               sink host
      --stream-subscription-post-request-sink-settings string                           stream-subscription-post-request-sink-settings (JSON)
      --stream-subscription-post-request-sink-type string                               stream-subscription-post-request-sink-type
      --stream-subscription-post-request-sink-uri string                                any publicly reachable http endpoint
      --stream-subscription-post-request-type string                                    stream-subscription-post-request-type
```

## delete-stream-subscription-by-uuid

Delete Subscription

This API provides capability to delete user's Stream Subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions delete-stream-subscription-by-uuid [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --stream-id string         Stream UUID (required)
      --subscription-id string   Stream Subscription UUID (required)
```

## get-stream-subscription-by-uuid

Get Subscription

This API provides capability to delete user's get Stream Subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions get-stream-subscription-by-uuid [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --stream-id string         Stream UUID (required)
      --subscription-id string   Stream Subscription UUID (required)
```

## get-stream-subscriptions

Get Subscriptions

This API provides capability to retrieve stream subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions get-stream-subscriptions [flags]
```

**Options**

```
      --limit int          limit field
      --offset int         offset field
      --request string     JSON payload for additional optional fields not exposed as flags
      --stream-id string   Stream UUID (required)
```

## search-stream-subscriptions

Search Stream Subscriptions

This API provides capability to search stream subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions search-stream-subscriptions [flags]
```

**Options**

```
      --request string                                                               JSON payload for additional optional fields not exposed as flags
      --stream-subscription-search-request-additional-properties string              stream-subscription-search-request-additional-properties (JSON)
      --stream-subscription-search-request-filter-additional-properties string       stream-subscription-search-request-filter-additional-properties (JSON)
      --stream-subscription-search-request-filter-and string                         stream-subscription-search-request-filter-and (JSON array)
      --stream-subscription-search-request-pagination-additional-properties string   stream-subscription-search-request-pagination-additional-properties (JSON)
      --stream-subscription-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --stream-subscription-search-request-pagination-offset int                     Index of the first element.
      --stream-subscription-search-request-sort string                               stream-subscription-search-request-sort (JSON array)
```

## update-stream-subscription-by-uuid

Update Subscription

This API provides capability to update user's Stream Subscriptions

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-subscriptions update-stream-subscription-by-uuid [flags]
```

**Options**

```
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
      --stream-id string                                                               Stream UUID (required)
      --stream-subscription-put-request-additional-properties string                   stream-subscription-put-request-additional-properties (JSON)
      --stream-subscription-put-request-description string                             Customer-provided stream subscription description
      --stream-subscription-put-request-enabled[=true|false]                           Stream subscription enabled status
      --stream-subscription-put-request-event-selector-additional-properties string    stream-subscription-put-request-event-selector-additional-properties (JSON)
      --stream-subscription-put-request-event-selector-except string                   stream-subscription-put-request-event-selector-except (JSON array)
      --stream-subscription-put-request-event-selector-include string                  stream-subscription-put-request-event-selector-include (JSON array)
      --stream-subscription-put-request-filters-additional-properties string           stream-subscription-put-request-filters-additional-properties (JSON)
      --stream-subscription-put-request-filters-and string                             stream-subscription-put-request-filters-and (JSON array)
      --stream-subscription-put-request-metric-selector-additional-properties string   stream-subscription-put-request-metric-selector-additional-properties (JSON)
      --stream-subscription-put-request-metric-selector-except string                  stream-subscription-put-request-metric-selector-except (JSON array)
      --stream-subscription-put-request-metric-selector-include string                 stream-subscription-put-request-metric-selector-include (JSON array)
      --stream-subscription-put-request-name string                                    Customer-provided stream subscription name
      --stream-subscription-put-request-sink-additional-properties string              stream-subscription-put-request-sink-additional-properties (JSON)
      --stream-subscription-put-request-sink-batch-enabled[=true|false]                batch mode on/off
      --stream-subscription-put-request-sink-batch-size-max int                        maximum batch size
      --stream-subscription-put-request-sink-batch-wait-time-max int                   maximum batch waiting time
      --stream-subscription-put-request-sink-credential string                         stream-subscription-put-request-sink-credential (JSON)
      --stream-subscription-put-request-sink-host string                               sink host
      --stream-subscription-put-request-sink-settings string                           stream-subscription-put-request-sink-settings (JSON)
      --stream-subscription-put-request-sink-type string                               stream-subscription-put-request-sink-type
      --stream-subscription-put-request-sink-uri string                                any publicly reachable http endpoint
      --stream-subscription-put-request-type string                                    stream-subscription-put-request-type
      --subscription-id string                                                         Stream Subscription UUID (required)
```

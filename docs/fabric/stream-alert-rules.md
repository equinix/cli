# equinix fabric stream-alert-rules

Manage stream-alert-rules resources

Commands for managing stream-alert-rules resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-stream-alert-rules](#create-stream-alert-rules) | Create Stream Alert Rule |
| [delete-stream-alert-rule-by-uuid](#delete-stream-alert-rule-by-uuid) | Delete Stream Alert Rule |
| [get-stream-alert-rule-by-uuid](#get-stream-alert-rule-by-uuid) | Get Stream Alert Rule |
| [get-stream-alert-rules](#get-stream-alert-rules) | Get Stream Alert Rules |
| [update-stream-alert-rule-by-uuid](#update-stream-alert-rule-by-uuid) | Update Stream Alert Rule |

## create-stream-alert-rules

Create Stream Alert Rule

This API provides capability to create user's Stream Alert Rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-alert-rules create-stream-alert-rules [flags]
```

**Options**

```
      --alert-rule-post-request-additional-properties string                        alert-rule-post-request-additional-properties (JSON)
      --alert-rule-post-request-description string                                  Customer-provided stream description
      --alert-rule-post-request-detection-method-additional-properties string       alert-rule-post-request-detection-method-additional-properties (JSON)
      --alert-rule-post-request-detection-method-critical-threshold string          Stream alert rule metric critical threshold
      --alert-rule-post-request-detection-method-operand string                     alert-rule-post-request-detection-method-operand
      --alert-rule-post-request-detection-method-type string                        alert-rule-post-request-detection-method-type
      --alert-rule-post-request-detection-method-warning-threshold string           Stream alert rule metric warning threshold
      --alert-rule-post-request-detection-method-window-size string                 Stream alert rule metric window size
      --alert-rule-post-request-enabled[=true|false]                                Stream alert rule enabled status
      --alert-rule-post-request-metric-selector-additional-properties string        alert-rule-post-request-metric-selector-additional-properties (JSON)
      --alert-rule-post-request-metric-selector-include string                      Stream alert rule filtered by metric name (JSON array)
      --alert-rule-post-request-name string                                         Customer-provided stream name
      --alert-rule-post-request-resource-selector-additional-properties string      alert-rule-post-request-resource-selector-additional-properties (JSON)
      --alert-rule-post-request-resource-selector-include /fabric/v4/ports/<uuid>   ### Supported metric names to use on filters with property /subject:   * /fabric/v4/ports/<uuid> - port metrics   * `/fabric/v4/connections/<uuid>` - connection metrics   * `/fabric/v4/metros/<metroCode>` - metro latency metrics (JSON array)
      --alert-rule-post-request-type string                                         alert-rule-post-request-type
      --request string                                                              JSON payload for additional optional fields not exposed as flags
      --stream-id string                                                            Stream UUID (required)
```

## delete-stream-alert-rule-by-uuid

Delete Stream Alert Rule

This API provides capability to delete a user's stream alert rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-alert-rules delete-stream-alert-rule-by-uuid [flags]
```

**Options**

```
      --alert-rule-id string   alert rule UUID (required)
      --request string         JSON payload for request body fields
      --stream-id string       Stream UUID (required)
```

## get-stream-alert-rule-by-uuid

Get Stream Alert Rule

This API provides capability to get user's stream alert rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-alert-rules get-stream-alert-rule-by-uuid [flags]
```

**Options**

```
      --alert-rule-id string   alert rule UUID (required)
      --request string         JSON payload for request body fields
      --stream-id string       Stream UUID (required)
```

## get-stream-alert-rules

Get Stream Alert Rules

This API provides capability to retrieve stream alert rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-alert-rules get-stream-alert-rules [flags]
```

**Options**

```
      --limit int          limit field
      --offset int         offset field
      --request string     JSON payload for additional optional fields not exposed as flags
      --stream-id string   Stream UUID (required)
```

## update-stream-alert-rule-by-uuid

Update Stream Alert Rule

This API provides capability to update a user's stream alert rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric stream-alert-rules update-stream-alert-rule-by-uuid [flags]
```

**Options**

```
      --alert-rule-id string                                                       alert rule UUID (required)
      --alert-rule-put-request-additional-properties string                        alert-rule-put-request-additional-properties (JSON)
      --alert-rule-put-request-description string                                  Customer-provided stream description
      --alert-rule-put-request-detection-method-additional-properties string       alert-rule-put-request-detection-method-additional-properties (JSON)
      --alert-rule-put-request-detection-method-critical-threshold string          Stream alert rule metric critical threshold
      --alert-rule-put-request-detection-method-operand string                     alert-rule-put-request-detection-method-operand
      --alert-rule-put-request-detection-method-type string                        alert-rule-put-request-detection-method-type
      --alert-rule-put-request-detection-method-warning-threshold string           Stream alert rule metric warning threshold
      --alert-rule-put-request-detection-method-window-size string                 Stream alert rule metric window size
      --alert-rule-put-request-enabled[=true|false]                                Stream alert rule enabled status
      --alert-rule-put-request-metric-selector-additional-properties string        alert-rule-put-request-metric-selector-additional-properties (JSON)
      --alert-rule-put-request-metric-selector-include string                      Stream alert rule filtered by metric name (JSON array)
      --alert-rule-put-request-name string                                         Customer-provided stream name
      --alert-rule-put-request-resource-selector-additional-properties string      alert-rule-put-request-resource-selector-additional-properties (JSON)
      --alert-rule-put-request-resource-selector-include /fabric/v4/ports/<uuid>   ### Supported metric names to use on filters with property /subject:   * /fabric/v4/ports/<uuid> - port metrics   * `/fabric/v4/connections/<uuid>` - connection metrics   * `/fabric/v4/metros/<metroCode>` - metro latency metrics (JSON array)
      --alert-rule-put-request-type string                                         alert-rule-put-request-type
      --request string                                                             JSON payload for additional optional fields not exposed as flags
      --stream-id string                                                           Stream UUID (required)
```

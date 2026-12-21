# equinix smartview power-events

Manage power-events resources

Commands for managing power-events resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-power-alert-configuration](#create-power-alert-configuration) | Create a power alert configuration |
| [delete-alert-configuration](#delete-alert-configuration) | Delete a power alert configuration |
| [get-power-events](#get-power-events) | Search power events |
| [pause-alert-configuration](#pause-alert-configuration) | Pause a power alert configuration |
| [resume-alert-configuration](#resume-alert-configuration) | Resume a power alert configuration |
| [search-alert-configurations](#search-alert-configurations) | Search power alert configurations |
| [update-power-alert-configuration](#update-power-alert-configuration) | Update a power alert configuration |

## create-power-alert-configuration

Create a power alert configuration

Creates a new power alert configuration for the specified account and IBX. The configuration defines the condition (event type and threshold) that triggers an alert and the list of recipients to be notified via email, SMS or API Subscription. Assets can be scoped at the CAGE, CABINET, or CIRCUIT level.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events create-power-alert-configuration [flags]
```

**Options**

```
      --create-alert-configuration-command-account-no string                        Customer account number
      --create-alert-configuration-command-additional-properties string             create-alert-configuration-command-additional-properties (JSON)
      --create-alert-configuration-command-assets-additional-properties string      create-alert-configuration-command-assets-additional-properties (JSON)
      --create-alert-configuration-command-assets-cabinet string                    List of cabinet assets to monitor (JSON array)
      --create-alert-configuration-command-assets-cage string                       List of cage assets to monitor (JSON array)
      --create-alert-configuration-command-assets-circuit string                    List of circuit assets to monitor (JSON array)
      --create-alert-configuration-command-condition-additional-properties string   create-alert-configuration-command-condition-additional-properties (JSON)
      --create-alert-configuration-command-condition-condition-type string          The type of condition that triggers the alert (e.g., EXCEEDS, FALLS_BELOW)
      --create-alert-configuration-command-condition-event-type string              The power metric being monitored (e.g., CAGE_DRAW, CABINET_DRAW_TO_USABLE_KVA)
      --create-alert-configuration-command-condition-threshold string               create-alert-configuration-command-condition-threshold (JSON)
      --create-alert-configuration-command-ibx string                               IBX code where the alert should be monitored
      --create-alert-configuration-command-recipients string                        List of recipients to be notified when the alert condition is met (JSON array)
      --create-alert-configuration-command-section string                           Section type for the alert. Use POWER for power-related alerts.
      --request string                                                              JSON payload for additional optional fields not exposed as flags
```

## delete-alert-configuration

Delete a power alert configuration

Permanently deletes a power alert configuration identified by its `alertConfigurationUid`. Deleted configurations cannot be recovered. Consider pausing a configuration instead if you want to temporarily stop alerts without losing the configuration.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events delete-alert-configuration [flags]
```

**Options**

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to delete (required)
      --request string                   JSON payload for request body fields
```

## get-power-events

Search power events

This endpoint returns all power events in a paginated way. Allows narrowing returned results by submitting additional query filters. Results can be filtered by IBX, status, and collection date. Both `limit` and `offset` are required to control pagination.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events get-power-events [flags]
```

**Options**

```
      --edge-collected-on string   edge-collected-on field
      --ibx string                 ibx field (JSON or string)
      --limit int                  limit field
      --offset int                 offset field
      --request string             JSON payload for additional optional fields not exposed as flags
      --status string              status field (JSON or string)
```

## pause-alert-configuration

Pause a power alert configuration

Pauses an active power alert configuration. When paused, the configuration will not trigger any new power event alerts until it is resumed. The configuration remains accessible and can be resumed at any time.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events pause-alert-configuration [flags]
```

**Options**

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to pause (required)
      --request string                   JSON payload for request body fields
```

## resume-alert-configuration

Resume a power alert configuration

Resumes a previously paused power alert configuration, returning it to ACTIVE state. Once resumed, the configuration will begin triggering alerts again when its defined conditions are met.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events resume-alert-configuration [flags]
```

**Options**

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to resume (required)
      --request string                   JSON payload for request body fields
```

## search-alert-configurations

Search power alert configurations

Returns a paginated list of power alert configurations matching the specified filters. Results can be filtered by IBX and state. Both `limit` and `offset` are required to control pagination.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events search-alert-configurations [flags]
```

**Options**

```
      --ibx string       ibx field (JSON or string)
      --limit int        limit field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
      --state string     state field (JSON or string)
```

## update-power-alert-configuration

Update a power alert configuration

Updates an existing power alert configuration identified by its `alertConfigurationUid`. You can update the condition, threshold, recipients, and assets associated with the configuration. You can also change the state of the configuration to ACTIVE, PAUSED, or DELETED.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events update-power-alert-configuration [flags]
```

**Options**

```
      --request string                                                              JSON payload for additional optional fields not exposed as flags
      --update-alert-configuration-command-additional-properties string             update-alert-configuration-command-additional-properties (JSON)
      --update-alert-configuration-command-alert-configuration-uid string           Unique identifier of the power alert configuration to update
      --update-alert-configuration-command-assets-additional-properties string      update-alert-configuration-command-assets-additional-properties (JSON)
      --update-alert-configuration-command-assets-cabinet string                    update-alert-configuration-command-assets-cabinet (JSON array)
      --update-alert-configuration-command-assets-cage string                       update-alert-configuration-command-assets-cage (JSON array)
      --update-alert-configuration-command-assets-circuit string                    update-alert-configuration-command-assets-circuit (JSON array)
      --update-alert-configuration-command-condition-additional-properties string   update-alert-configuration-command-condition-additional-properties (JSON)
      --update-alert-configuration-command-condition-condition-type string          The type of condition that triggers the alert (e.g., EXCEEDS, FALLS_BELOW)
      --update-alert-configuration-command-condition-event-type string              The power metric being monitored (e.g., CAGE_DRAW, CABINET_DRAW_TO_USABLE_KVA)
      --update-alert-configuration-command-condition-threshold string               update-alert-configuration-command-condition-threshold (JSON)
      --update-alert-configuration-command-recipients string                        Updated list of recipients (JSON array)
      --update-alert-configuration-command-state string                             update-alert-configuration-command-state
```

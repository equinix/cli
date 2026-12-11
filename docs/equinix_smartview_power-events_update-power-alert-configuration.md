## equinix smartview power-events update-power-alert-configuration

Update a power alert configuration

### Synopsis

Updates an existing power alert configuration identified by its `alertConfigurationUid`. You can update the condition, threshold, recipients, and assets associated with the configuration. You can also change the state of the configuration to ACTIVE, PAUSED, or DELETED.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events update-power-alert-configuration [flags]
```

### Options

```
  -h, --help[=true|false]                                                           help for update-power-alert-configuration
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

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview power-events](equinix_smartview_power-events.md)	 - Manage power-events resources


## equinix smartview power-events create-power-alert-configuration

Create a power alert configuration

### Synopsis

Creates a new power alert configuration for the specified account and IBX. The configuration defines the condition (event type and threshold) that triggers an alert and the list of recipients to be notified via email, SMS or API Subscription. Assets can be scoped at the CAGE, CABINET, or CIRCUIT level.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events create-power-alert-configuration [flags]
```

### Options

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
  -h, --help[=true|false]                                                           help for create-power-alert-configuration
      --request string                                                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview power-events](equinix_smartview_power-events.md)	 - Manage power-events resources


## equinix smartview streaming-subscription-api update-subscription

Update subscription

### Synopsis

This endpoint allows users to modify and update an existing streaming subscription for a given organization. Request payload replaces current subscription.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api update-subscription [flags]
```

### Options

```
  -h, --help[=true|false]                                                        help for update-subscription
      --id string                                                                id (required)
      --request string                                                           JSON payload for additional optional fields not exposed as flags
      --subscription-request-additional-properties string                        subscription-request-additional-properties (JSON)
      --subscription-request-channel-additional-properties string                subscription-request-channel-additional-properties (JSON)
      --subscription-request-channel-aws-iot-core-channel-configuration string   subscription-request-channel-aws-iot-core-channel-configuration (JSON)
      --subscription-request-channel-azure-channel-configuration string          subscription-request-channel-azure-channel-configuration (JSON)
      --subscription-request-channel-channel-type string                         subscription-request-channel-channel-type
      --subscription-request-channel-rest-channel-configuration Location         The configuration for a 'REST' channel. No parameters are required; send an empty object. Use the subscription ID returned in the Location header to consume the real-time feed from the Equinix API. (JSON)
      --subscription-request-channel-webhook-channel-configuration string        subscription-request-channel-webhook-channel-configuration (JSON)
      --subscription-request-message-type-additional-properties string           subscription-request-message-type-additional-properties (JSON)
      --subscription-request-message-type-asset string                           List of asset message type to subscribe (JSON array)
      --subscription-request-message-type-custom-alert string                    List of custom alert message type to subscribe (JSON array)
      --subscription-request-message-type-environmental string                   List of environmental message type to subscribe (JSON array)
      --subscription-request-message-type-metered-power string                   List of metered power message type to subscribe (JSON array)
      --subscription-request-message-type-power string                           List of power message type to subscribe (JSON array)
      --subscription-request-message-type-system-alert string                    List of system alert message type to subscribe (JSON array)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview streaming-subscription-api](equinix_smartview_streaming-subscription-api.md)	 - Manage streaming-subscription-api resources


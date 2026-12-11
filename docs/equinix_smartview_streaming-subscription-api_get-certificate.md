## equinix smartview streaming-subscription-api get-certificate

Get subscription certificate endpoint

### Synopsis

The Certificate endpoint allows users to retrieve certificates based on the specified channelType (AWS_IOT_CORE and WEBHOOK)

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-certificate [flags]
```

### Options

```
      --channel-type string   channel-type field
  -h, --help[=true|false]     help for get-certificate
      --request string        JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview streaming-subscription-api](equinix_smartview_streaming-subscription-api.md)	 - Manage streaming-subscription-api resources


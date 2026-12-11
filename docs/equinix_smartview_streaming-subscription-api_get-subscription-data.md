## equinix smartview streaming-subscription-api get-subscription-data

Retrieve subscription data via REST

### Synopsis

This endpoint allows users to obtain API+ near real time data via a simple REST endpoint by employing subscription ID alongside other specified criteria, enabling a comprehensive and targeted approach to data retrieval. Subscription data endpoint works for the REST Channel only.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-subscription-data [flags]
```

### Options

```
  -h, --help[=true|false]        help for get-subscription-data
      --ibxs string              ibxs field (JSON or string)
      --limit int                limit field
      --message-types string     message-types field (JSON or string)
      --offset int               offset field
      --request string           JSON payload for additional optional fields not exposed as flags
      --stream-ids string        stream-ids field (JSON or string)
      --subscription-id string   Subscription ID (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview streaming-subscription-api](equinix_smartview_streaming-subscription-api.md)	 - Manage streaming-subscription-api resources


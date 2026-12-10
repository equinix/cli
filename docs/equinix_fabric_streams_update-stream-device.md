## equinix fabric streams update-stream-device

Attach Network Edge Device Interfaces

### Synopsis

This API provides capability to attach a Network Edge Device and its interfaces to a stream. The provided interfaces list is the complete desired set: interfaces not in the list are detached, new interfaces are attached. An empty or absent interfaces list detaches all currently attached interfaces. metricsEnabled must be true when interfaces are provided.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams update-stream-device [flags]
```

### Options

```
      --device-id string                                         Network Edge Device UUID (required)
  -h, --help[=true|false]                                        help for update-stream-device
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --stream-device-put-request-additional-properties string   stream-device-put-request-additional-properties (JSON)
      --stream-device-put-request-interfaces string              Complete desired set of Network Edge Device interfaces attached to the stream. Interfaces not in the list are detached; an empty or absent list detaches all interfaces. (JSON array)
      --stream-device-put-request-metrics-enabled[=true|false]   enable metric. Must be true when interfaces are provided
      --stream-id string                                         Stream UUID (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric streams](equinix_fabric_streams.md)	 - Manage streams resources


## equinix smartview smart-view-environment-apis get-sensor-readings

Retrieve IBX sensors current readings

### Synopsis

Returns current environmental (temperature and humidity) sensor readings for the given IBX code in a paginated way.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-sensor-readings [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-sensor-readings
      --ibx string          IBX where the sensor is located. (required)
      --limit int           limit field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
      --type-_ string       type-_ field
      --zone string         zone field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-environment-apis](equinix_smartview_smart-view-environment-apis.md)	 - Manage smart-view-environment-apis resources


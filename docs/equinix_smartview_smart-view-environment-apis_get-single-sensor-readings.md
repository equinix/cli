## equinix smartview smart-view-environment-apis get-single-sensor-readings

Retrieve Single sensor current value(s)

### Synopsis

Returns current environmental sensor readings such as temperature and humidity for the given sensor ID and IBX code.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-single-sensor-readings [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-single-sensor-readings
      --ibx string          IBX where the sensor is located. (required)
      --request string      JSON payload for request body fields
      --sensor-id string    Id of sensor to read. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-environment-apis](equinix_smartview_smart-view-environment-apis.md)	 - Manage smart-view-environment-apis resources


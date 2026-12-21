# equinix smartview smart-view-environment-apis

Manage smart-view-environment-apis resources

Commands for managing smart-view-environment-apis resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-current-environment-data](#get-current-environment-data) | Retrieve current environmental data |
| [get-sensor-readings](#get-sensor-readings) | Retrieve IBX sensors current readings |
| [get-single-sensor-readings](#get-single-sensor-readings) | Retrieve Single sensor current value(s) |
| [get-trending-environment-data](#get-trending-environment-data) | Retrieve trending environmental data |
| [list-current-environment-data](#list-current-environment-data) | Retrieve a list of environmental data |

## get-current-environment-data

Retrieve current environmental data

The API returns environment information on temperature and humidity from inputs (ibx, zone)

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-current-environment-data [flags]
```

**Options**

```
      --account-no string    account-no field
      --ibx string           ibx field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
```

## get-sensor-readings

Retrieve IBX sensors current readings

Returns current environmental (temperature and humidity) sensor readings for the given IBX code in a paginated way.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-sensor-readings [flags]
```

**Options**

```
      --ibx string       IBX where the sensor is located. (required)
      --limit int        limit field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
      --type-_ string    type-_ field
      --zone string      zone field
```

## get-single-sensor-readings

Retrieve Single sensor current value(s)

Returns current environmental sensor readings such as temperature and humidity for the given sensor ID and IBX code.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-single-sensor-readings [flags]
```

**Options**

```
      --ibx string         IBX where the sensor is located. (required)
      --request string     JSON payload for request body fields
      --sensor-id string   Id of sensor to read. (required)
```

## get-trending-environment-data

Retrieve trending environmental data

The API returns trending environment information (temperature and humidity) for input ibx, zone.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis get-trending-environment-data [flags]
```

**Options**

```
      --account-no string    account-no field
      --data-point string    data-point field
      --ibx string           ibx field
      --interval string      interval field
      --level-type string    level-type field
      --level-value string   level-value field
      --request string       JSON payload for additional optional fields not exposed as flags
```

## list-current-environment-data

Retrieve a list of environmental data

The API returns environment info (humidity and temperature) for all the values for input level type IBX, ZONE.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-environment-apis list-current-environment-data [flags]
```

**Options**

```
      --account-no string   account-no field
      --ibx string          ibx field
      --level-type string   level-type field
      --request string      JSON payload for additional optional fields not exposed as flags
```

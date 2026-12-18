# equinix fabric metros

Manage metros resources

Commands for managing metros resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-metro-by-code](#get-metro-by-code) | Get Metro by Code |
| [get-metros](#get-metros) | Get Metros |

## get-metro-by-code

Get Metro by Code

GET Metros retrieves all Equinix Fabric metros, as well as latency data between each metro location

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metros get-metro-by-code [flags]
```

**Options**

```
      --metro-code string   Metro Code (required)
      --request string      JSON payload for request body fields
```

## get-metros

Get Metros

GET All Subscriber Metros with an option query parameter to return all Equinix Fabric metros in which the customer has a presence, as well as latency data for each location

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metros get-metros [flags]
```

**Options**

```
      --limit int         limit field
      --offset int        offset field
      --presence string   presence field
      --request string    JSON payload for additional optional fields not exposed as flags
```

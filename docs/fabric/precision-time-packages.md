# equinix fabric precision-time-packages

Manage precision-time-packages resources

Commands for managing precision-time-packages resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-time-services-package-by-code](#get-time-services-package-by-code) | Get Package By Code |
| [get-time-services-packages](#get-time-services-packages) | Get Packages |

## get-time-services-package-by-code

Get Package By Code

The API provides capability to get timing service's package by code

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-packages get-time-services-package-by-code [flags]
```

**Options**

```
      --package-code string   Package Code (required)
      --request string        JSON payload for request body fields
```

## get-time-services-packages

Get Packages

The API provides capability to get timing service's packages

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-packages get-time-services-packages [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

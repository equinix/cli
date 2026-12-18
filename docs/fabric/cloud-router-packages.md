# equinix fabric cloud-router-packages

Manage cloud-router-packages resources

Commands for managing cloud-router-packages resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-cloud-router-package-by-code](#get-cloud-router-package-by-code) | Get Package Details |
| [get-cloud-router-packages](#get-cloud-router-packages) | List Packages |

## get-cloud-router-package-by-code

Get Package Details

This API provides capability to retrieve user's Cloud Routers Package Details

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-router-packages get-cloud-router-package-by-code [flags]
```

**Options**

```
      --request string               JSON payload for request body fields
      --router-package-code string   assigned Cloud Router package identifier (required)
```

## get-cloud-router-packages

List Packages

This API provides capability to retrieve user's Cloud Routers Packages

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-router-packages get-cloud-router-packages [flags]
```

**Options**

```
      --limit int        limit field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
```

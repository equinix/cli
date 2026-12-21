# equinix fabric port-packages

Manage port-packages resources

Commands for managing port-packages resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-port-packages](#get-port-packages) | List Port Packages |

## get-port-packages

List Port Packages

Get All Port Packages returns details of all available port packages for the specified user credentials

Use --request flag to provide optional JSON payload fields.

```
equinix fabric port-packages get-port-packages [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

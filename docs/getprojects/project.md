# equinix getprojects project

Manage project resources

Commands for managing project resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-all-projects](#get-all-projects) | To retrieve projects of a root organization |

## get-all-projects

To retrieve projects of a root organization

To get projects associated to a root organization based on the user permissions

Use --request flag to provide optional JSON payload fields.

```
equinix getprojects project get-all-projects [flags]
```

**Options**

```
      --include-inbox[=true|false]         include-inbox field
      --include-permissions[=true|false]   include-permissions field
      --limit int                          limit field
      --offset int                         offset field
      --request string                     JSON payload for additional optional fields not exposed as flags
```

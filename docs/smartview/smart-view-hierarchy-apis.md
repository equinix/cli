# equinix smartview smart-view-hierarchy-apis

Manage smart-view-hierarchy-apis resources

Commands for managing smart-view-hierarchy-apis resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-location-hierarchy](#get-location-hierarchy) | Retrieve the Location Hierarchy |
| [get-power-hierarchy](#get-power-hierarchy) | Retrieve the Power Hierarchy |

## get-location-hierarchy

Retrieve the Location Hierarchy

This endpoint returns the location hierarchy and provides data for invoking other APIs such as Environmental APIs that require location hierarchy information.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-hierarchy-apis get-location-hierarchy [flags]
```

**Options**

```
      --account-no string   account-no field
      --ibx string          ibx field
      --request string      JSON payload for additional optional fields not exposed as flags
```

## get-power-hierarchy

Retrieve the Power Hierarchy

This endpoint returns the power hierarchy and provides data for invoking other APIs such as Power APIs that require power hierarchy information.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-hierarchy-apis get-power-hierarchy [flags]
```

**Options**

```
      --account-no string   account-no field
      --ibx string          ibx field
      --request string      JSON payload for additional optional fields not exposed as flags
```

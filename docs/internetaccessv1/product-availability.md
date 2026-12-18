# equinix internetaccessv1 product-availability

Manage product-availability resources

Commands for managing product-availability resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-ibx](#get-ibx) | Returns requested IBX where EIA is available |
| [get-ibxs](#get-ibxs) | Returns IBXs where EIA is available |

## get-ibx

Returns requested IBX where EIA is available

Get IBX

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 product-availability get-ibx [flags]
```

**Options**

```
      --connection-aside-access-point-type string   connection-aside-access-point-type field
      --ibx string                                  Ibx code (required)
      --request string                              JSON payload for additional optional fields not exposed as flags
      --service-connection-type string              service-connection-type field
```

## get-ibxs

Returns IBXs where EIA is available

Get IBXs

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 product-availability get-ibxs [flags]
```

**Options**

```
      --connection-aside-access-point-type string   connection-aside-access-point-type field
      --limit int                                   limit field
      --offset int                                  offset field
      --request string                              JSON payload for additional optional fields not exposed as flags
      --service-connection-type string              service-connection-type field
```

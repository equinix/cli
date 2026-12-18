# equinix internetaccessv1 purchase-orders

Manage purchase-orders resources

Commands for managing purchase-orders resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-purchase-order](#get-purchase-order) | Get specified purchase order |
| [get-purchase-orders](#get-purchase-orders) | List purchase orders |

## get-purchase-order

Get specified purchase order

Returns single purchase order

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 purchase-orders get-purchase-order [flags]
```

**Options**

```
      --account-number string   Number of account to search by (required)
      --number string           purchase order number (required)
      --request string          JSON payload for request body fields
```

## get-purchase-orders

List purchase orders

List purchase orders

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 purchase-orders get-purchase-orders [flags]
```

**Options**

```
      --account-number string   Number of account to search by (required)
      --category string         category field
      --limit int               limit field
      --locations-ibx string    locations-ibx field
      --offset int              offset field
      --request string          JSON payload for additional optional fields not exposed as flags
```

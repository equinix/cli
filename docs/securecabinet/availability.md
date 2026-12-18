# equinix securecabinet availability

Manage availability resources

Commands for managing availability resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-products-availability](#get-products-availability) | Secure Cabinet availability. |

## get-products-availability

Secure Cabinet availability.

Returns the availability of Secure Cabinets and recommended additional products for provided billing account.

Use --request flag to provide optional JSON payload fields.

```
equinix securecabinet availability get-products-availability [flags]
```

**Options**

```
      --account-number string   Billing Account Number. (required)
      --request string          JSON payload for request body fields
```

# equinix bas billing-account

Manage billing-account resources

Commands for managing billing-account resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-billing-account-by-account-id](#get-billing-account-by-account-id) | Get Billing account detail by account id |
| [get-billing-account-by-account-number](#get-billing-account-by-account-number) | Get billing account detail by account number |
| [search-billing-account](#search-billing-account) | Get customer's billing accounts |

## get-billing-account-by-account-id

Get Billing account detail by account id

Get billing account detail by account id

Use --request flag to provide optional JSON payload fields.

```
equinix bas billing-account get-billing-account-by-account-id [flags]
```

**Options**

```
      --account-id string   Billing Account Id (required)
      --request string      JSON payload for request body fields
```

## get-billing-account-by-account-number

Get billing account detail by account number

Get billing account detail by account number

Use --request flag to provide optional JSON payload fields.

```
equinix bas billing-account get-billing-account-by-account-number [flags]
```

**Options**

```
      --account-number string   Billing account number (required)
      --request string          JSON payload for request body fields
```

## search-billing-account

Get customer's billing accounts

Get customer's billing accounts

Use --request flag to provide optional JSON payload fields.

```
equinix bas billing-account search-billing-account [flags]
```

**Options**

```
      --request string                                JSON payload for additional optional fields not exposed as flags
      --search-request-account-status string          List of account status to search. (JSON array)
      --search-request-additional-properties string   search-request-additional-properties (JSON)
      --search-request-ibx-code string                IBX where billing account can place order.
      --search-request-limit int                      Specifies the page size.
      --search-request-metro-code string              Metro where billing account can place order.
      --search-request-offset int                     Specifies where to start a page. It is the starting point of the collection returned from the server.
      --search-request-project-id string              Project id where billing account associated with.
```

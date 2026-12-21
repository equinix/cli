# equinix fabric marketplace-subscriptions

Manage marketplace-subscriptions resources

Commands for managing marketplace-subscriptions resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-subscription-by-id](#get-subscription-by-id) | Get Subscription |

## get-subscription-by-id

Get Subscription

The API provides capability to get subscription

Use --request flag to provide optional JSON payload fields.

```
equinix fabric marketplace-subscriptions get-subscription-by-id [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --subscription-id string   Subscription UUID (required)
```

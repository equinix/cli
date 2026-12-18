# equinix supportplans smart-hands-support-plans

Manage smart-hands-support-plans resources

Commands for managing smart-hands-support-plans resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [retrieve-smart-hands-support-plans](#retrieve-smart-hands-support-plans) | Retrieve Smart Hands support plans |

## retrieve-smart-hands-support-plans

Retrieve Smart Hands support plans

This method retrieves all the available Smart Hands support plans and its remaining minutes to consume for a user with Smart Hands support plans viewing permission.

Use --request flag to provide optional JSON payload fields.

```
equinix supportplans smart-hands-support-plans retrieve-smart-hands-support-plans [flags]
```

**Options**

```
      --account-numbers string   account-numbers field (JSON or string)
      --ibxs string              ibxs field (JSON or string)
      --limit int                limit field
      --offset int               offset field
      --plan-ids string          plan-ids field (JSON or string)
      --request string           JSON payload for additional optional fields not exposed as flags
      --sorts string             sorts field (JSON or string)
```

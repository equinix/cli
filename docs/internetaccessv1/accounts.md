# equinix internetaccessv1 accounts

Manage accounts resources

Commands for managing accounts resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [account-agreements](#account-agreements) | Lists account agreement statuses |
| [list-accounts](#list-accounts) | Lists accounts available for user within IBX |
| [single-account](#single-account) | Returns a single account |

## account-agreements

Lists account agreement statuses

Account agreements for given account number.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 accounts account-agreements [flags]
```

**Options**

```
      --account-number string   Number of account to search by (required)
      --ibx string              ibx field
      --limit int               limit field
      --offset int              offset field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## list-accounts

Lists accounts available for user within IBX

List all accounts that are available for EIA ordering in a given IBX.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 accounts list-accounts [flags]
```

**Options**

```
      --limit int                           limit field
      --offset int                          offset field
      --operational-units-ibxs-ibx string   operational-units-ibxs-ibx field
      --project-project-id string           project-project-id field
      --request string                      JSON payload for additional optional fields not exposed as flags
```

## single-account

Returns a single account

Account object for given account number.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 accounts single-account [flags]
```

**Options**

```
      --account-number string   Number of account to search by (required)
      --request string          JSON payload for request body fields
```

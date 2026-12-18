# equinix fabric ip-blocks

Manage ip-blocks resources

Commands for managing ip-blocks resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [delete-ip-block-by-id](#delete-ip-block-by-id) | Delete IP Block by ID |
| [get-ip-block](#get-ip-block) | Retrieve IP Block by ID |
| [patch-ip-block-by-id](#patch-ip-block-by-id) | Update IP Block by ID |
| [search-ip-blocks](#search-ip-blocks) | Search IP Blocks |
| [submit-ip-block](#submit-ip-block) | Create IP Block |

## delete-ip-block-by-id

Delete IP Block by ID

Delete IP Block by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ip-blocks delete-ip-block-by-id [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the IP Block (required)
```

## get-ip-block

Retrieve IP Block by ID

Retrieve IP Block by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ip-blocks get-ip-block [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the IP Block (required)
```

## patch-ip-block-by-id

Update IP Block by ID

patch IP Block by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ip-blocks patch-ip-block-by-id [flags]
```

**Options**

```
      --patch-ip-block-request-body-item string   patch-ip-block-request-body-item field (JSON or string)
      --request string                            JSON payload for additional optional fields not exposed as flags
      --uuid string                               UUID of the IP Block (required)
```

## search-ip-blocks

Search IP Blocks

Search for IP Blocks based on criteria

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ip-blocks search-ip-blocks [flags]
```

**Options**

```
      --ip-blocks-search-request-body-additional-properties string              ip-blocks-search-request-body-additional-properties (JSON)
      --ip-blocks-search-request-body-filter-additional-properties string       ip-blocks-search-request-body-filter-additional-properties (JSON)
      --ip-blocks-search-request-body-filter-and string                         ip-blocks-search-request-body-filter-and (JSON array)
      --ip-blocks-search-request-body-pagination-additional-properties string   ip-blocks-search-request-body-pagination-additional-properties (JSON)
      --ip-blocks-search-request-body-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --ip-blocks-search-request-body-pagination-offset int                     Index of the first element.
      --ip-blocks-search-request-body-sort string                               ip-blocks-search-request-body-sort (JSON array)
      --request string                                                          JSON payload for additional optional fields not exposed as flags
```

## submit-ip-block

Create IP Block

Submits new Equinix owned or customer owned IP Block request

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ip-blocks submit-ip-block [flags]
```

**Options**

```
      --request string                                                          JSON payload for additional optional fields not exposed as flags
      --submit-ip-block-request-body-account-account-number string              account number
      --submit-ip-block-request-body-account-additional-properties string       submit-ip-block-request-body-account-additional-properties (JSON)
      --submit-ip-block-request-body-additional-properties string               submit-ip-block-request-body-additional-properties (JSON)
      --submit-ip-block-request-body-location-additional-properties string      submit-ip-block-request-body-location-additional-properties (JSON)
      --submit-ip-block-request-body-location-metro-code string                 submit-ip-block-request-body-location-metro-code
      --submit-ip-block-request-body-location-metro-href string                 Metro URL path for the linked resource
      --submit-ip-block-request-body-order-additional-properties string         submit-ip-block-request-body-order-additional-properties (JSON)
      --submit-ip-block-request-body-order-order-line string                    submit-ip-block-request-body-order-order-line (JSON)
      --submit-ip-block-request-body-order-order-number string                  submit-ip-block-request-body-order-order-number (JSON)
      --submit-ip-block-request-body-order-purchase-order-number string         submit-ip-block-request-body-order-purchase-order-number (JSON)
      --submit-ip-block-request-body-prefix string                              CIDR prefix
      --submit-ip-block-request-body-prefix-length int                          IpBlockPrefix length
      --submit-ip-block-request-body-project-additional-properties string       submit-ip-block-request-body-project-additional-properties (JSON)
      --submit-ip-block-request-body-project-project-id string                  project id
      --submit-ip-block-request-body-regulations-additional-properties string   submit-ip-block-request-body-regulations-additional-properties (JSON)
      --submit-ip-block-request-body-regulations-addressing-plans string        List of addressing plans (JSON array)
      --submit-ip-block-request-body-regulations-questions string               submit-ip-block-request-body-regulations-questions (JSON)
      --submit-ip-block-request-body-type string                                submit-ip-block-request-body-type
```

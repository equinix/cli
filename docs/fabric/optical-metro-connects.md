# equinix fabric optical-metro-connects

Manage optical-metro-connects resources

Commands for managing optical-metro-connects resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-bulk-optical-connect](#create-bulk-optical-connect) | Create Dual Diverse Optical Metro Connect Service |
| [create-optical-connect](#create-optical-connect) | Create Optical Metro Connect Service |
| [get-optical-connect-by-uuid](#get-optical-connect-by-uuid) | Get Optical Metro Connect Service |
| [search-optical-connect](#search-optical-connect) | Search Optical Metro Connect Services |

## create-bulk-optical-connect

Create Dual Diverse Optical Metro Connect Service

Create a dual diverse pair of circuits on separate optical paths.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric optical-metro-connects create-bulk-optical-connect [flags]
```

**Options**

```
      --bulk-optical-connect-request-additional-properties string   bulk-optical-connect-request-additional-properties (JSON)
      --bulk-optical-connect-request-data string                    The two connections forming the diverse pair — one PRIMARY and one             SECONDARY. (JSON array)
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## create-optical-connect

Create Optical Metro Connect Service

Create a single Optical Metro Connect circuit.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric optical-metro-connects create-optical-connect [flags]
```

**Options**

```
      --optical-connect-post-request-a-side-additional-properties string       optical-connect-post-request-a-side-additional-properties (JSON)
      --optical-connect-post-request-a-side-demarcation-point string           optical-connect-post-request-a-side-demarcation-point (JSON)
      --optical-connect-post-request-account-account-name string               Account name
      --optical-connect-post-request-account-account-number int                Account number
      --optical-connect-post-request-account-additional-properties string      optical-connect-post-request-account-additional-properties (JSON)
      --optical-connect-post-request-account-global-cust-id string             Account name
                                                                               Deprecated
      --optical-connect-post-request-account-global-org-id string              Global organization identifier
      --optical-connect-post-request-account-global-organization-name string   Global organization name
      --optical-connect-post-request-account-org-id int                        Customer organization identifier
      --optical-connect-post-request-account-organization-name string          Customer organization name
      --optical-connect-post-request-account-reseller-account-name string      Reseller account name
      --optical-connect-post-request-account-reseller-account-number int       Reseller account number
      --optical-connect-post-request-account-reseller-org-id int               Reseller customer organization identifier
      --optical-connect-post-request-account-reseller-ucm-id string            Reseller account ucmId
      --optical-connect-post-request-account-ucm-id string                     Account ucmId
      --optical-connect-post-request-additional-properties string              optical-connect-post-request-additional-properties (JSON)
      --optical-connect-post-request-bandwidth int                             Connection bandwidth Mbps. <br> Available bandwidths depend on the IBX pair. <br> 1000 - 1 Gbps. <br> 10000 - 10 Gbps. <br> 100000 - 100 Gbps. <br>
      --optical-connect-post-request-bmmr-type string                          optical-connect-post-request-bmmr-type
      --optical-connect-post-request-connection-destination-type string        optical-connect-post-request-connection-destination-type
      --optical-connect-post-request-notifications string                      Contacts to notify about connection configuration and status changes (JSON array)
      --optical-connect-post-request-order-additional-properties string        optical-connect-post-request-order-additional-properties (JSON)
      --optical-connect-post-request-order-customer-reference-id string        Your own reference for this connection.
      --optical-connect-post-request-order-order-number string                 Equinix order reference number.
      --optical-connect-post-request-order-purchase-order-number string        Purchase order number reference.
      --optical-connect-post-request-path-type string                          optical-connect-post-request-path-type
      --optical-connect-post-request-redundancy-additional-properties string   optical-connect-post-request-redundancy-additional-properties (JSON)
      --optical-connect-post-request-redundancy-group string                   Redundancy group identifier
      --optical-connect-post-request-redundancy-priority string                optical-connect-post-request-redundancy-priority
      --optical-connect-post-request-type string                               optical-connect-post-request-type
      --optical-connect-post-request-z-side-additional-properties string       optical-connect-post-request-z-side-additional-properties (JSON)
      --optical-connect-post-request-z-side-demarcation-point string           optical-connect-post-request-z-side-demarcation-point (JSON)
      --optical-connect-post-request-z-side-loa string                         optical-connect-post-request-z-side-loa (JSON)
      --optical-connect-post-request-z-side-location string                    optical-connect-post-request-z-side-location (JSON)
      --request string                                                         JSON payload for additional optional fields not exposed as flags
```

## get-optical-connect-by-uuid

Get Optical Metro Connect Service

Get a single Optical Metro Connect by UUID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric optical-metro-connects get-optical-connect-by-uuid [flags]
```

**Options**

```
      --optical-connect-id string   Unique identifier of an Optical Connect. (required)
      --request string              JSON payload for request body fields
```

## search-optical-connect

Search Optical Metro Connect Services

Get Optical Metro Connects matching the supplied criteria, with optional filtering, pagination and sorting.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric optical-metro-connects search-optical-connect [flags]
```

**Options**

```
      --optical-connect-search-request-additional-properties string              optical-connect-search-request-additional-properties (JSON)
      --optical-connect-search-request-filter-additional-properties string       optical-connect-search-request-filter-additional-properties (JSON)
      --optical-connect-search-request-filter-and string                         optical-connect-search-request-filter-and (JSON array)
      --optical-connect-search-request-pagination-additional-properties string   optical-connect-search-request-pagination-additional-properties (JSON)
      --optical-connect-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --optical-connect-search-request-pagination-offset int                     Index of the first element.
      --optical-connect-search-request-sort string                               optical-connect-search-request-sort (JSON array)
      --request string                                                           JSON payload for additional optional fields not exposed as flags
```

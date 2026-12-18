# equinix fabric routing-protocols

Manage routing-protocols resources

Commands for managing routing-protocols resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-connection-routing-protocol](#create-connection-routing-protocol) | Create Routing Protocol |
| [create-connection-routing-protocols-in-bulk](#create-connection-routing-protocols-in-bulk) | Bulk Create Routing Protocols |
| [delete-connection-routing-protocol-by-uuid](#delete-connection-routing-protocol-by-uuid) | Delete Protocol |
| [get-connection-routing-protocol-all-bgp-actions](#get-connection-routing-protocol-all-bgp-actions) | Get BGP Actions |
| [get-connection-routing-protocol-by-uuid](#get-connection-routing-protocol-by-uuid) | Get Protocol |
| [get-connection-routing-protocols](#get-connection-routing-protocols) | Get Routing Protocols |
| [get-connection-routing-protocols-bgp-action-by-uuid](#get-connection-routing-protocols-bgp-action-by-uuid) | Get BGP Action |
| [get-connection-routing-protocols-change-by-uuid](#get-connection-routing-protocols-change-by-uuid) | Get Change By ID |
| [get-connection-routing-protocols-changes](#get-connection-routing-protocols-changes) | Get Routing Protocol Changes |
| [patch-connection-routing-protocol-by-uuid](#patch-connection-routing-protocol-by-uuid) | Patch Protocol |
| [post-connection-routing-protocol-bgp-action-by-uuid](#post-connection-routing-protocol-bgp-action-by-uuid) | Clear/Reset BGP |
| [replace-connection-routing-protocol-by-uuid](#replace-connection-routing-protocol-by-uuid) | Replace Protocol |
| [validate-routing-protocol](#validate-routing-protocol) | Validate Subnet |

## create-connection-routing-protocol

Create Routing Protocol

This API provides capability to create Routing Protocol for connections

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols create-connection-routing-protocol [flags]
```

**Options**

```
      --connection-id string                                                               Connection Id (required)
      --request string                                                                     JSON payload for additional optional fields not exposed as flags
      --routing-protocol-base-routing-protocol-bgp-type-additional-properties string       routing-protocol-base-routing-protocol-bgp-type-additional-properties (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-as-override-enabled[=true|false]   Enable AS number override
      --routing-protocol-base-routing-protocol-bgp-type-bfd string                         routing-protocol-base-routing-protocol-bgp-type-bfd (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-bgp-auth-key string                BGP authorization key
      --routing-protocol-base-routing-protocol-bgp-type-bgp-ipv4 string                    routing-protocol-base-routing-protocol-bgp-type-bgp-ipv4 (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-bgp-ipv6 string                    routing-protocol-base-routing-protocol-bgp-type-bgp-ipv6 (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-customer-asn int                   Customer asn
      --routing-protocol-base-routing-protocol-bgp-type-name string                        routing-protocol-base-routing-protocol-bgp-type-name
      --routing-protocol-base-routing-protocol-bgp-type-type string                        routing-protocol-base-routing-protocol-bgp-type-type
      --routing-protocol-base-routing-protocol-direct-type-additional-properties string    routing-protocol-base-routing-protocol-direct-type-additional-properties (JSON)
      --routing-protocol-base-routing-protocol-direct-type-direct-ipv4 string              routing-protocol-base-routing-protocol-direct-type-direct-ipv4 (JSON)
      --routing-protocol-base-routing-protocol-direct-type-direct-ipv6 string              routing-protocol-base-routing-protocol-direct-type-direct-ipv6 (JSON)
      --routing-protocol-base-routing-protocol-direct-type-name string                     routing-protocol-base-routing-protocol-direct-type-name
      --routing-protocol-base-routing-protocol-direct-type-type string                     routing-protocol-base-routing-protocol-direct-type-type
```

## create-connection-routing-protocols-in-bulk

Bulk Create Routing Protocols

This API provides capability to create Routing Protocol for connections

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols create-connection-routing-protocols-in-bulk [flags]
```

**Options**

```
      --connection-id string                                                    Connection Id (required)
      --connection-routing-protocol-post-request-additional-properties string   connection-routing-protocol-post-request-additional-properties (JSON)
      --connection-routing-protocol-post-request-data string                    Connection routing protocol configuration (JSON array)
      --request string                                                          JSON payload for additional optional fields not exposed as flags
```

## delete-connection-routing-protocol-by-uuid

Delete Protocol

This API provides capability to delete Routing Protocols on virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols delete-connection-routing-protocol-by-uuid [flags]
```

**Options**

```
      --connection-id string         Connection Id (required)
      --request string               JSON payload for request body fields
      --routing-protocol-id string   Routing Protocol Id (required)
```

## get-connection-routing-protocol-all-bgp-actions

Get BGP Actions

This API provides capability to get all BGP actions status

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocol-all-bgp-actions [flags]
```

**Options**

```
      --connection-id string         Connection Id (required)
      --limit int                    limit field
      --offset int                   offset field
      --request string               JSON payload for additional optional fields not exposed as flags
      --routing-protocol-id string   Routing Protocol Id (required)
```

## get-connection-routing-protocol-by-uuid

Get Protocol

This API provides capability to accept/reject user's virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocol-by-uuid [flags]
```

**Options**

```
      --connection-id string         Connection Id (required)
      --request string               JSON payload for request body fields
      --routing-protocol-id string   Routing Protocol Id (required)
```

## get-connection-routing-protocols

Get Routing Protocols

This API provides capability to get Routing Protocols for connections

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocols [flags]
```

**Options**

```
      --connection-id string   Connection Id (required)
      --limit int              limit field
      --offset int             offset field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-connection-routing-protocols-bgp-action-by-uuid

Get BGP Action

This API provides capability to retrieve specific BGP action

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocols-bgp-action-by-uuid [flags]
```

**Options**

```
      --action-id string             BGP Action UUID (required)
      --connection-id string         Connection Id (required)
      --request string               JSON payload for request body fields
      --routing-protocol-id string   Routing Protocol Id (required)
```

## get-connection-routing-protocols-change-by-uuid

Get Change By ID

This API provides capability to retrieve specific Routing Protocol Change

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocols-change-by-uuid [flags]
```

**Options**

```
      --change-id string             Routing Protocol Change UUID (required)
      --connection-id string         Connection Id (required)
      --request string               JSON payload for request body fields
      --routing-protocol-id string   Routing Protocol Id (required)
```

## get-connection-routing-protocols-changes

Get Routing Protocol Changes

This API provides capability to retrieve user's Routing Protocol Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocols-changes [flags]
```

**Options**

```
      --connection-id string         Connection Id (required)
      --limit int                    limit field
      --offset int                   offset field
      --request string               JSON payload for additional optional fields not exposed as flags
      --routing-protocol-id string   Routing Protocol Id (required)
```

## patch-connection-routing-protocol-by-uuid

Patch Protocol

This API provides capability to partially update Routing Protocols on a virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols patch-connection-routing-protocol-by-uuid [flags]
```

**Options**

```
      --connection-change-operation string   connection-change-operation field (JSON or string)
      --connection-id string                 Connection Id (required)
      --request string                       JSON payload for additional optional fields not exposed as flags
      --routing-protocol-id string           Routing Protocol Id (required)
```

## post-connection-routing-protocol-bgp-action-by-uuid

Clear/Reset BGP

This API provides capability to clear/reset Routing Protocols BGP session

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols post-connection-routing-protocol-bgp-action-by-uuid [flags]
```

**Options**

```
      --bgp-action-request-additional-properties string   bgp-action-request-additional-properties (JSON)
      --bgp-action-request-type string                    bgp-action-request-type
      --connection-id string                              Connection Id (required)
      --request string                                    JSON payload for additional optional fields not exposed as flags
      --routing-protocol-id string                        Routing Protocol Id (required)
```

## replace-connection-routing-protocol-by-uuid

Replace Protocol

This API provides capability to replace complete Routing Protocols on a virtual connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols replace-connection-routing-protocol-by-uuid [flags]
```

**Options**

```
      --connection-id string                                                               Connection Id (required)
      --request string                                                                     JSON payload for additional optional fields not exposed as flags
      --routing-protocol-base-routing-protocol-bgp-type-additional-properties string       routing-protocol-base-routing-protocol-bgp-type-additional-properties (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-as-override-enabled[=true|false]   Enable AS number override
      --routing-protocol-base-routing-protocol-bgp-type-bfd string                         routing-protocol-base-routing-protocol-bgp-type-bfd (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-bgp-auth-key string                BGP authorization key
      --routing-protocol-base-routing-protocol-bgp-type-bgp-ipv4 string                    routing-protocol-base-routing-protocol-bgp-type-bgp-ipv4 (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-bgp-ipv6 string                    routing-protocol-base-routing-protocol-bgp-type-bgp-ipv6 (JSON)
      --routing-protocol-base-routing-protocol-bgp-type-customer-asn int                   Customer asn
      --routing-protocol-base-routing-protocol-bgp-type-name string                        routing-protocol-base-routing-protocol-bgp-type-name
      --routing-protocol-base-routing-protocol-bgp-type-type string                        routing-protocol-base-routing-protocol-bgp-type-type
      --routing-protocol-base-routing-protocol-direct-type-additional-properties string    routing-protocol-base-routing-protocol-direct-type-additional-properties (JSON)
      --routing-protocol-base-routing-protocol-direct-type-direct-ipv4 string              routing-protocol-base-routing-protocol-direct-type-direct-ipv4 (JSON)
      --routing-protocol-base-routing-protocol-direct-type-direct-ipv6 string              routing-protocol-base-routing-protocol-direct-type-direct-ipv6 (JSON)
      --routing-protocol-base-routing-protocol-direct-type-name string                     routing-protocol-base-routing-protocol-direct-type-name
      --routing-protocol-base-routing-protocol-direct-type-type string                     routing-protocol-base-routing-protocol-direct-type-type
      --routing-protocol-id string                                                         Routing Protocol Id (required)
```

## validate-routing-protocol

Validate Subnet

This API provides capability to validate all subnets associated with any connection in the given FCR

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols validate-routing-protocol [flags]
```

**Options**

```
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --router-id string                                       Cloud Router UUID (required)
      --validate-request-additional-properties string          validate-request-additional-properties (JSON)
      --validate-request-filter-additional-properties string   validate-request-filter-additional-properties (JSON)
      --validate-request-filter-and string                     validate-request-filter-and (JSON array)
```

# equinix fabric as-ns

Manage as-ns resources

Commands for managing as-ns resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-asn](#create-asn) | Execute create-asn operation |
| [delete-asn-by-id](#delete-asn-by-id) | Execute delete-asn-by-id operation |
| [get-asn-by-id](#get-asn-by-id) | Execute get-asn-by-id operation |
| [patch-asn-by-id](#patch-asn-by-id) | Execute patch-asn-by-id operation |
| [search-asns](#search-asns) | Execute search-asns operation |

## create-asn

Execute create-asn operation

Execute the create-asn operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix fabric as-ns create-asn [flags]
```

**Options**

```
      --create-asn-request-additional-properties string                               create-asn-request-additional-properties (JSON)
      --create-asn-request-location-additional-properties string                      create-asn-request-location-additional-properties (JSON)
      --create-asn-request-location-ibx string                                        Deprecated
      --create-asn-request-location-metro-code string                                 create-asn-request-location-metro-code
      --create-asn-request-location-metro-href string                                 create-asn-request-location-metro-href
      --create-asn-request-location-metro-name string                                 create-asn-request-location-metro-name
      --create-asn-request-location-region string                                     create-asn-request-location-region
      --create-asn-request-number int                                                 ASN number used for public ASN creation.
      --create-asn-request-ownership-challenge-details-additional-properties string   create-asn-request-ownership-challenge-details-additional-properties (JSON)
      --create-asn-request-ownership-challenge-details-type string                    create-asn-request-ownership-challenge-details-type
      --create-asn-request-project-additional-properties string                       create-asn-request-project-additional-properties (JSON)
      --create-asn-request-project-project-id string                                  Subscriber-assigned project ID
      --create-asn-request-range string                                               create-asn-request-range
      --create-asn-request-rir-region string                                          create-asn-request-rir-region
      --request string                                                                JSON payload for additional optional fields not exposed as flags
```

## delete-asn-by-id

Execute delete-asn-by-id operation

Execute the delete-asn-by-id operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix fabric as-ns delete-asn-by-id [flags]
```

**Options**

```
      --id string        id (required)
      --request string   JSON payload for request body fields
```

## get-asn-by-id

Execute get-asn-by-id operation

Execute the get-asn-by-id operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix fabric as-ns get-asn-by-id [flags]
```

**Options**

```
      --id string        id (required)
      --request string   JSON payload for request body fields
```

## patch-asn-by-id

Execute patch-asn-by-id operation

Execute the patch-asn-by-id operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix fabric as-ns patch-asn-by-id [flags]
```

**Options**

```
      --asn-patch-operation string   asn-patch-operation field (JSON or string)
      --id string                    id (required)
      --request string               JSON payload for additional optional fields not exposed as flags
```

## search-asns

Execute search-asns operation

Execute the search-asns operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix fabric as-ns search-asns [flags]
```

**Options**

```
      --asn-search-request-body-additional-properties string              asn-search-request-body-additional-properties (JSON)
      --asn-search-request-body-filter-additional-properties string       asn-search-request-body-filter-additional-properties (JSON)
      --asn-search-request-body-filter-and string                         asn-search-request-body-filter-and (JSON array)
      --asn-search-request-body-filter-operator string                    asn-search-request-body-filter-operator
      --asn-search-request-body-filter-or string                          asn-search-request-body-filter-or (JSON array)
      --asn-search-request-body-filter-property string                    asn-search-request-body-filter-property
      --asn-search-request-body-filter-values string                      asn-search-request-body-filter-values (JSON array)
      --asn-search-request-body-pagination-additional-properties string   asn-search-request-body-pagination-additional-properties (JSON)
      --asn-search-request-body-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --asn-search-request-body-pagination-offset int                     Index of the first element.
      --asn-search-request-body-sort string                               asn-search-request-body-sort (JSON array)
      --request string                                                    JSON payload for additional optional fields not exposed as flags
```

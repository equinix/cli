# equinix diloa loa

Manage loa resources

Commands for managing loa resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [cancel-by-uuid](#cancel-by-uuid) | Delete Digital LOA document |
| [create](#create) | Create Digital LOA document |
| [find-by-uuid](#find-by-uuid) | Get specified Digital LOA document. |
| [patch-by-uuid](#patch-by-uuid) | Modify a Digital LOA document |
| [perform-action](#perform-action) | Perform action on Digital LOA document. |
| [search](#search) | Retrieve Digital LOA Documents |

## cancel-by-uuid

Delete Digital LOA document

Invalidates a specified Digital LOA document and sets its status to CANCELLED.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa cancel-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Digital LOA document identifier. (required)
```

## create

Create Digital LOA document

Creates a Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa create [flags]
```

**Options**

```
      --create-loa-additional-properties string             create-loa-additional-properties (JSON)
      --create-loa-notes string                             Additional information, added to the Digital LOA document, that should be taken under consideration.
      --create-loa-products string                          Specification of services that the given LOA document is valid for. (JSON array)
      --create-loa-provider-additional-properties string    create-loa-provider-additional-properties (JSON)
      --create-loa-provider-contacts string                 Organization contact information. (JSON array)
      --create-loa-requestor-additional-properties string   create-loa-requestor-additional-properties (JSON)
      --create-loa-requestor-type string                    create-loa-requestor-type
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## find-by-uuid

Get specified Digital LOA document.

Returns details of a specified Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa find-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Digital LOA document identifier. (required)
```

## patch-by-uuid

Modify a Digital LOA document

Modifies a given Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa patch-by-uuid [flags]
```

**Options**

```
      --patch-document string   patch-document field (JSON or string)
      --request string          JSON payload for additional optional fields not exposed as flags
      --uuid string             Digital LOA document identifier. (required)
```

## perform-action

Perform action on Digital LOA document.

Performs an action on a given Digital LOA document.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa perform-action [flags]
```

**Options**

```
      --request string                             JSON payload for additional optional fields not exposed as flags
      --user-action-additional-properties string   user-action-additional-properties (JSON)
      --user-action-type string                    user-action-type
      --uuid string                                Digital LOA document identifier. (required)
```

## search

Retrieve Digital LOA Documents

Returns Digital LOA documents that match the specified criteria.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa search [flags]
```

**Options**

```
      --limit int                                        limit field
      --loa-search-additional-properties string          loa-search-additional-properties (JSON)
      --loa-search-filter-additional-properties string   loa-search-filter-additional-properties (JSON)
      --loa-search-filter-and string                     Search criterion list (JSON array)
      --offset int                                       offset field
      --request string                                   JSON payload for additional optional fields not exposed as flags
      --sort string                                      sort field (JSON or string)
```

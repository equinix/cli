# equinix fabric application-domains

Manage application-domains resources

Commands for managing application-domains resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-app-domain](#create-app-domain) | Create Domain |
| [delete-app-domain-by-uuid](#delete-app-domain-by-uuid) | Delete Domain |
| [get-app-domain-by-uuid](#get-app-domain-by-uuid) | Get Domain |
| [get-attached-app-links-by-app-domain-id](#get-attached-app-links-by-app-domain-id) | Get Attached Links for Domain |
| [search-app-domains](#search-app-domains) | Search Domains |
| [update-app-domain-by-uuid](#update-app-domain-by-uuid) | Update Domain |

## create-app-domain

Create Domain

This API provides capability to create user's App Domain

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains create-app-domain [flags]
```

**Options**

```
      --app-domain-post-request-additional-properties string           app-domain-post-request-additional-properties (JSON)
      --app-domain-post-request-description string                     Customer-provided App Domain description
      --app-domain-post-request-name string                            Customer-provided App Domain name
      --app-domain-post-request-project-additional-properties string   app-domain-post-request-project-additional-properties (JSON)
      --app-domain-post-request-project-project-id string              Subscriber-assigned project ID
      --app-domain-post-request-type string                            app-domain-post-request-type
      --request string                                                 JSON payload for additional optional fields not exposed as flags
```

## delete-app-domain-by-uuid

Delete Domain

This API provides capability to delete user's Domain

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains delete-app-domain-by-uuid [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --request string         JSON payload for request body fields
```

## get-app-domain-by-uuid

Get Domain

This API provides capability to retrieve user's Domain

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains get-app-domain-by-uuid [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --request string         JSON payload for request body fields
```

## get-attached-app-links-by-app-domain-id

Get Attached Links for Domain

This API provides capability to retrieve App Links attached to an App Domain

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains get-attached-app-links-by-app-domain-id [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --limit int              limit field
      --offset int             offset field
      --order string           order field
      --request string         JSON payload for additional optional fields not exposed as flags
      --state string           state field (JSON or string)
      --style string           style field
```

## search-app-domains

Search Domains

The API provides capability to get list of user's App Domains using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains search-app-domains [flags]
```

**Options**

```
      --app-domain-search-request-additional-properties string              app-domain-search-request-additional-properties (JSON)
      --app-domain-search-request-filter-additional-properties string       app-domain-search-request-filter-additional-properties (JSON)
      --app-domain-search-request-filter-and string                         app-domain-search-request-filter-and (JSON array)
      --app-domain-search-request-pagination-additional-properties string   app-domain-search-request-pagination-additional-properties (JSON)
      --app-domain-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-domain-search-request-pagination-offset int                     Index of the first element.
      --app-domain-search-request-sort string                               app-domain-search-request-sort (JSON array)
      --request string                                                      JSON payload for additional optional fields not exposed as flags
```

## update-app-domain-by-uuid

Update Domain

This API provides capability to update user's Domain

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-domains update-app-domain-by-uuid [flags]
```

**Options**

```
      --app-domain-change-operation string   app-domain-change-operation field (JSON or string)
      --app-domain-id string                 App Domain UUID (required)
      --request string                       JSON payload for additional optional fields not exposed as flags
```

# equinix fabric application-processors

Manage application-processors resources

Commands for managing application-processors resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-app-processor-by-uuid](#get-app-processor-by-uuid) | Get Processor |
| [search-app-processors](#search-app-processors) | Search Processors |

## get-app-processor-by-uuid

Get Processor

This API provides capability to retrieve user's App Processor

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-processors get-app-processor-by-uuid [flags]
```

**Options**

```
      --app-processor-id string   App Processor UUID (required)
      --request string            JSON payload for request body fields
```

## search-app-processors

Search Processors

The API provides capability to get list of user's App Processors using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-processors search-app-processors [flags]
```

**Options**

```
      --app-processor-search-request-additional-properties string              app-processor-search-request-additional-properties (JSON)
      --app-processor-search-request-filter-additional-properties string       app-processor-search-request-filter-additional-properties (JSON)
      --app-processor-search-request-filter-and string                         app-processor-search-request-filter-and (JSON array)
      --app-processor-search-request-pagination-additional-properties string   app-processor-search-request-pagination-additional-properties (JSON)
      --app-processor-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-processor-search-request-pagination-offset int                     Index of the first element.
      --app-processor-search-request-sort string                               app-processor-search-request-sort (JSON array)
      --request string                                                         JSON payload for additional optional fields not exposed as flags
```

# equinix fabric application-links

Manage application-links resources

Commands for managing application-links resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [attach-app-domain-to-app-link](#attach-app-domain-to-app-link) | Attach Domain to Link |
| [attach-app-processor-to-app-link](#attach-app-processor-to-app-link) | Attach Processor to Link |
| [attach-app-service-to-app-link](#attach-app-service-to-app-link) | Attach Service to Link |
| [create-app-link](#create-app-link) | Create Link |
| [delete-app-link-by-uuid](#delete-app-link-by-uuid) | Delete Link |
| [detach-app-domain-from-app-link](#detach-app-domain-from-app-link) | Detach Domain from Link |
| [detach-app-processor-from-app-link](#detach-app-processor-from-app-link) | Detach App Processor from App Link |
| [detach-app-service-from-app-link](#detach-app-service-from-app-link) | Detach Service from Link |
| [get-app-link-by-uuid](#get-app-link-by-uuid) | Get Link |
| [get-attached-app-domain-by-uuid](#get-attached-app-domain-by-uuid) | Get Attached Domain for Link |
| [get-attached-app-domains-by-app-link-id](#get-attached-app-domains-by-app-link-id) | Get Attached Domains for Link |
| [get-attached-app-processor](#get-attached-app-processor) | Get attached App Processor for App Link |
| [get-attached-app-processors-by-app-link-id](#get-attached-app-processors-by-app-link-id) | Get attached Processors for Link |
| [get-attached-app-service-by-uuid](#get-attached-app-service-by-uuid) | Get Attached Service for Link |
| [get-attached-app-services-by-app-link-id](#get-attached-app-services-by-app-link-id) | Get Attached Services for Link |
| [search-app-links](#search-app-links) | Search Links |
| [search-attached-app-domains](#search-attached-app-domains) | Search Attached Domains for Link |
| [search-attached-app-processors](#search-attached-app-processors) | Search attached Processors to Link |
| [search-attached-app-services](#search-attached-app-services) | Search Attached Services for Link |
| [update-app-link-by-uuid](#update-app-link-by-uuid) | Update Link |
| [update-app-service-attachment-to-app-link](#update-app-service-attachment-to-app-link) | Update Service Attachment for Link |

## attach-app-domain-to-app-link

Attach Domain to Link

This API provides ability to attach the user's App Domain to App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links attach-app-domain-to-app-link [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --app-link-id string     App Link UUID (required)
      --request string         JSON payload for request body fields
```

## attach-app-processor-to-app-link

Attach Processor to Link

This API provides ability to attach an App Processor to an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links attach-app-processor-to-app-link [flags]
```

**Options**

```
      --app-link-attach-processor-request-additional-properties string   app-link-attach-processor-request-additional-properties (JSON)
      --app-link-attach-processor-request-config string                  Base64-encoded configuration for the processor attachment
      --app-link-id string                                               App Link UUID (required)
      --app-processor-id string                                          App Processor UUID (required)
      --request string                                                   JSON payload for additional optional fields not exposed as flags
```

## attach-app-service-to-app-link

Attach Service to Link

This API provides ability to attach the user's App Service to App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links attach-app-service-to-app-link [flags]
```

**Options**

```
      --app-link-attach-service-request-additional-properties string   app-link-attach-service-request-additional-properties (JSON)
      --app-link-attach-service-request-destination-ip string          Target IP for forwarding API requests
      --app-link-attach-service-request-geo-scope string               Geo scope for the App Service
      --app-link-id string                                             App Link UUID (required)
      --app-service-id string                                          App Service UUID (required)
      --request string                                                 JSON payload for additional optional fields not exposed as flags
```

## create-app-link

Create Link

This API provides capability to create user's Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links create-app-link [flags]
```

**Options**

```
      --app-link-post-request-additional-properties string           app-link-post-request-additional-properties (JSON)
      --app-link-post-request-bandwidth int                          App Link aggregated data transfer capacity in Mbps
      --app-link-post-request-description string                     Customer-provided App Link description
      --app-link-post-request-ipv4-subnet string                     Customer-provided IP subnet for AppLink setup (/29 or larger subnet)
      --app-link-post-request-name string                            Customer-provided App Link name
      --app-link-post-request-project-additional-properties string   app-link-post-request-project-additional-properties (JSON)
      --app-link-post-request-project-project-id string              Subscriber-assigned project ID
      --app-link-post-request-router-additional-properties string    app-link-post-request-router-additional-properties (JSON)
      --app-link-post-request-router-uuid string                     Cloud Router UUID
      --app-link-post-request-type string                            app-link-post-request-type
      --request string                                               JSON payload for additional optional fields not exposed as flags
```

## delete-app-link-by-uuid

Delete Link

This API provides capability to delete user's Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links delete-app-link-by-uuid [flags]
```

**Options**

```
      --app-link-id string   App Link UUID (required)
      --request string       JSON payload for request body fields
```

## detach-app-domain-from-app-link

Detach Domain from Link

This API provides ability to detach App Domain from App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links detach-app-domain-from-app-link [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --app-link-id string     App Link UUID (required)
      --request string         JSON payload for request body fields
```

## detach-app-processor-from-app-link

Detach App Processor from App Link

This API provides ability to detach an App Processor from an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links detach-app-processor-from-app-link [flags]
```

**Options**

```
      --app-link-id string        App Link UUID (required)
      --app-processor-id string   App Processor UUID (required)
      --request string            JSON payload for request body fields
```

## detach-app-service-from-app-link

Detach Service from Link

This API provides ability to detach App Service from App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links detach-app-service-from-app-link [flags]
```

**Options**

```
      --app-link-id string      App Link UUID (required)
      --app-service-id string   App Service UUID (required)
      --request string          JSON payload for request body fields
```

## get-app-link-by-uuid

Get Link

This API provides capability to retrieve user's Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-app-link-by-uuid [flags]
```

**Options**

```
      --app-link-id string   App Link UUID (required)
      --request string       JSON payload for request body fields
```

## get-attached-app-domain-by-uuid

Get Attached Domain for Link

This API provides ability to retrieve an App Domain attached to an App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-domain-by-uuid [flags]
```

**Options**

```
      --app-domain-id string   App Domain UUID (required)
      --app-link-id string     App Link UUID (required)
      --request string         JSON payload for request body fields
```

## get-attached-app-domains-by-app-link-id

Get Attached Domains for Link

This API provides capability to retrieve App Domains attached to an App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-domains-by-app-link-id [flags]
```

**Options**

```
      --app-link-id string         App Link UUID (required)
      --attachment-status string   attachment-status field (JSON or string)
      --limit int                  limit field
      --offset int                 offset field
      --order string               order field
      --request string             JSON payload for additional optional fields not exposed as flags
      --style string               style field
```

## get-attached-app-processor

Get attached App Processor for App Link

This API provides ability to get an App Processor attached to an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-processor [flags]
```

**Options**

```
      --app-link-id string        App Link UUID (required)
      --app-processor-id string   App Processor UUID (required)
      --request string            JSON payload for request body fields
```

## get-attached-app-processors-by-app-link-id

Get attached Processors for Link

This API provides capability to retrieve App Processors attached to an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-processors-by-app-link-id [flags]
```

**Options**

```
      --app-link-id string         App Link UUID (required)
      --attachment-status string   attachment-status field (JSON or string)
      --limit int                  limit field
      --offset int                 offset field
      --order string               order field
      --request string             JSON payload for additional optional fields not exposed as flags
      --style string               style field
```

## get-attached-app-service-by-uuid

Get Attached Service for Link

This API provides ability to retrieve an App Service attached to an App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-service-by-uuid [flags]
```

**Options**

```
      --app-link-id string      App Link UUID (required)
      --app-service-id string   App Service UUID (required)
      --request string          JSON payload for request body fields
```

## get-attached-app-services-by-app-link-id

Get Attached Services for Link

This API provides capability to retrieve App Services attached to an App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-services-by-app-link-id [flags]
```

**Options**

```
      --app-link-id string         App Link UUID (required)
      --attachment-status string   attachment-status field (JSON or string)
      --limit int                  limit field
      --offset int                 offset field
      --order string               order field
      --request string             JSON payload for additional optional fields not exposed as flags
      --style string               style field
```

## search-app-links

Search Links

The API provides capability to get list of user's App Links using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links search-app-links [flags]
```

**Options**

```
      --app-link-search-request-additional-properties string              app-link-search-request-additional-properties (JSON)
      --app-link-search-request-filter-additional-properties string       app-link-search-request-filter-additional-properties (JSON)
      --app-link-search-request-filter-and string                         app-link-search-request-filter-and (JSON array)
      --app-link-search-request-pagination-additional-properties string   app-link-search-request-pagination-additional-properties (JSON)
      --app-link-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-link-search-request-pagination-offset int                     Index of the first element.
      --app-link-search-request-sort string                               app-link-search-request-sort (JSON array)
      --request string                                                    JSON payload for additional optional fields not exposed as flags
```

## search-attached-app-domains

Search Attached Domains for Link

The API provides capability to get list of user's attached App Domains using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links search-attached-app-domains [flags]
```

**Options**

```
      --app-link-attach-domain-search-request-additional-properties string              app-link-attach-domain-search-request-additional-properties (JSON)
      --app-link-attach-domain-search-request-filter-additional-properties string       app-link-attach-domain-search-request-filter-additional-properties (JSON)
      --app-link-attach-domain-search-request-filter-and string                         app-link-attach-domain-search-request-filter-and (JSON array)
      --app-link-attach-domain-search-request-pagination-additional-properties string   app-link-attach-domain-search-request-pagination-additional-properties (JSON)
      --app-link-attach-domain-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-link-attach-domain-search-request-pagination-offset int                     Index of the first element.
      --app-link-attach-domain-search-request-sort string                               app-link-attach-domain-search-request-sort (JSON array)
      --app-link-id string                                                              App Link UUID (required)
      --request string                                                                  JSON payload for additional optional fields not exposed as flags
```

## search-attached-app-processors

Search attached Processors to Link

The API provides capability to get list of App Processors attached to an App Link using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links search-attached-app-processors [flags]
```

**Options**

```
      --app-link-attach-processor-search-request-additional-properties string              app-link-attach-processor-search-request-additional-properties (JSON)
      --app-link-attach-processor-search-request-filter-additional-properties string       app-link-attach-processor-search-request-filter-additional-properties (JSON)
      --app-link-attach-processor-search-request-filter-and string                         app-link-attach-processor-search-request-filter-and (JSON array)
      --app-link-attach-processor-search-request-pagination-additional-properties string   app-link-attach-processor-search-request-pagination-additional-properties (JSON)
      --app-link-attach-processor-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-link-attach-processor-search-request-pagination-offset int                     Index of the first element.
      --app-link-attach-processor-search-request-sort string                               app-link-attach-processor-search-request-sort (JSON array)
      --app-link-id string                                                                 App Link UUID (required)
      --request string                                                                     JSON payload for additional optional fields not exposed as flags
```

## search-attached-app-services

Search Attached Services for Link

The API provides capability to get list of user's attached App Services using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links search-attached-app-services [flags]
```

**Options**

```
      --app-link-attach-service-search-request-additional-properties string              app-link-attach-service-search-request-additional-properties (JSON)
      --app-link-attach-service-search-request-filter-additional-properties string       app-link-attach-service-search-request-filter-additional-properties (JSON)
      --app-link-attach-service-search-request-filter-and string                         app-link-attach-service-search-request-filter-and (JSON array)
      --app-link-attach-service-search-request-pagination-additional-properties string   app-link-attach-service-search-request-pagination-additional-properties (JSON)
      --app-link-attach-service-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-link-attach-service-search-request-pagination-offset int                     Index of the first element.
      --app-link-attach-service-search-request-sort string                               app-link-attach-service-search-request-sort (JSON array)
      --app-link-id string                                                               App Link UUID (required)
      --request string                                                                   JSON payload for additional optional fields not exposed as flags
```

## update-app-link-by-uuid

Update Link

This API provides capability to update user's Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links update-app-link-by-uuid [flags]
```

**Options**

```
      --app-link-change-operation string   app-link-change-operation field (JSON or string)
      --app-link-id string                 App Link UUID (required)
      --request string                     JSON payload for additional optional fields not exposed as flags
```

## update-app-service-attachment-to-app-link

Update Service Attachment for Link

This API provides ability to update the App Service attachment to App Link

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links update-app-service-attachment-to-app-link [flags]
```

**Options**

```
      --app-link-app-service-attachment-change-operation string   app-link-app-service-attachment-change-operation field (JSON or string)
      --app-link-id string                                        App Link UUID (required)
      --app-service-id string                                     App Service UUID (required)
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

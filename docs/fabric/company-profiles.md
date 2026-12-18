# equinix fabric company-profiles

Manage company-profiles resources

Commands for managing company-profiles resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [attach-private-service-to-profile](#attach-private-service-to-profile) | Attach Private Service |
| [attach-service-profile-to-profile](#attach-service-profile-to-profile) | Attach Service Profile |
| [attach-tag-to-profile](#attach-tag-to-profile) | Attach Tag |
| [create-company-profile](#create-company-profile) | Create Company Profile |
| [delete-company-profile](#delete-company-profile) | Delete Company Profile |
| [detach-private-service-from-profile](#detach-private-service-from-profile) | Detach Private Service |
| [detach-service-profile-from-profile](#detach-service-profile-from-profile) | Detach Service Profile |
| [detach-tag-from-profile](#detach-tag-from-profile) | Detach Tag |
| [get-company-profile](#get-company-profile) | Get Company Profile by ID |
| [get-company-profile-private-services](#get-company-profile-private-services) | Get Private Services |
| [get-company-profile-service-profiles](#get-company-profile-service-profiles) | Get Service Profiles |
| [get-tags](#get-tags) | Get Tags |
| [search-company-profile](#search-company-profile) | Search Company Profiles |

## attach-private-service-to-profile

Attach Private Service

Attach a private service to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles attach-private-service-to-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --private-service-id string   Private Service UUID (required)
      --request string              JSON payload for request body fields
```

## attach-service-profile-to-profile

Attach Service Profile

Attach a service profile to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles attach-service-profile-to-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
      --service-profile-id string   Service Profile UUID (required)
```

## attach-tag-to-profile

Attach Tag

Attach a tag to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles attach-tag-to-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
      --tag-id string               Tag UUID (required)
```

## create-company-profile

Create Company Profile

Create a new company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles create-company-profile [flags]
```

**Options**

```
      --company-profile-request-additional-properties string   company-profile-request-additional-properties (JSON)
      --company-profile-request-contact-url string             company-profile-request-contact-url
      --company-profile-request-description string             company-profile-request-description
      --company-profile-request-name string                    company-profile-request-name
      --company-profile-request-notifications string           company-profile-request-notifications (JSON array)
      --company-profile-request-overview string                company-profile-request-overview
      --company-profile-request-point-of-contacts string       company-profile-request-point-of-contacts (JSON array)
      --company-profile-request-summary string                 company-profile-request-summary
      --company-profile-request-type string                    company-profile-request-type
      --company-profile-request-web-url string                 company-profile-request-web-url
      --request string                                         JSON payload for additional optional fields not exposed as flags
```

## delete-company-profile

Delete Company Profile

Delete company profile by UUID (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles delete-company-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
```

## detach-private-service-from-profile

Detach Private Service

Detach a private service from a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles detach-private-service-from-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --private-service-id string   Private Service UUID (required)
      --request string              JSON payload for request body fields
```

## detach-service-profile-from-profile

Detach Service Profile

Detach a service profile from a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles detach-service-profile-from-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
      --service-profile-id string   Service Profile UUID (required)
```

## detach-tag-from-profile

Detach Tag

Detach a tag from a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles detach-tag-from-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
      --tag-id string               Tag UUID (required)
```

## get-company-profile

Get Company Profile by ID

Get company profile details by UUID (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles get-company-profile [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
```

## get-company-profile-private-services

Get Private Services

Get all private services attached to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles get-company-profile-private-services [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
```

## get-company-profile-service-profiles

Get Service Profiles

Get all service profiles attached to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles get-company-profile-service-profiles [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
```

## get-tags

Get Tags

Get all tags attached to a company profile (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles get-tags [flags]
```

**Options**

```
      --company-profile-id string   Company Profile UUID (required)
      --request string              JSON payload for request body fields
```

## search-company-profile

Search Company Profiles

Search company profiles based on filter criteria (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric company-profiles search-company-profile [flags]
```

**Options**

```
      --company-profile-search-request-additional-properties string              company-profile-search-request-additional-properties (JSON)
      --company-profile-search-request-filter-additional-properties string       company-profile-search-request-filter-additional-properties (JSON)
      --company-profile-search-request-filter-and string                         company-profile-search-request-filter-and (JSON array)
      --company-profile-search-request-pagination-additional-properties string   company-profile-search-request-pagination-additional-properties (JSON)
      --company-profile-search-request-pagination-limit int                      Maximum number of search results returned per page. Number must be between 1 and 100, and the default is 20.
      --company-profile-search-request-pagination-next string                    URL relative to the next item in the response.
      --company-profile-search-request-pagination-offset int                     Index of the first item returned in the response. The default is 0.
      --company-profile-search-request-pagination-previous string                URL relative to the previous item in the response.
      --company-profile-search-request-pagination-total int                      Total number of elements returned.
      --company-profile-search-request-sort-additional-properties string         company-profile-search-request-sort-additional-properties (JSON)
      --company-profile-search-request-sort-direction string                     company-profile-search-request-sort-direction
      --company-profile-search-request-sort-property /name                       Property to sort by. Supported values:  * /name - Company profile name  * `/state` - Company profile state  * `/changeLog/updatedDateTime` - Date and time the profile was last updated  * `/changeLog/createdDateTime` - Date and time the profile was created
      --request string                                                           JSON payload for additional optional fields not exposed as flags
      --view-point string                                                        view-point field
```

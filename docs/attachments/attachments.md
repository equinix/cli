# equinix attachments attachments

Manage attachments resources

Commands for managing attachments resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-attachment](#create-attachment) | Upload a Multipart File |
| [delete-attachment](#delete-attachment) | Delete Attachment by Id |
| [get-attached-file](#get-attached-file) | Download Attachment File |
| [get-attachment](#get-attachment) | Get Attachment by Id |
| [get-attachments](#get-attachments) | Get List of Attachments |

## create-attachment

Upload a Multipart File

This method can be used to upload an attachment as a multipart file.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments create-attachment [flags]
```

**Options**

```
      --authorization string   authorization field
      --purpose string         purpose field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## delete-attachment

Delete Attachment by Id

This method deletes the attachment with a specific id value.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments delete-attachment [flags]
```

**Options**

```
      --attachment-id string   The id of the attachment. (required)
      --authorization string   authorization field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-attached-file

Download Attachment File

This method gets the binary file attachment with a specific attachment id value.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments get-attached-file [flags]
```

**Options**

```
      --attachment-id string   The id of the attachment record you want to get binary data from. (required)
      --authorization string   authorization field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-attachment

Get Attachment by Id

This method gets the metadata for the attachment file with a specific. attachment id value.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments get-attachment [flags]
```

**Options**

```
      --attachment-id string   The id of the attachment. (required)
      --authorization string   authorization field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-attachments

Get List of Attachments

This method gets the metadata for multiple attachments. The response is paginated and will output limited number of records per page.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments get-attachments [flags]
```

**Options**

```
      --attachment-ids string   attachment-ids field (JSON or string)
      --authorization string    authorization field
      --limit int               limit field
      --offset int              offset field
      --request string          JSON payload for additional optional fields not exposed as flags
```

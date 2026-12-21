# equinix networkedge download-image

Manage download-image resources

Commands for managing download-image resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-download-image-by-device-type](#get-download-image-by-device-type) | Download an Image |
| [get-downloadable-images-by-device-type](#get-downloadable-images-by-device-type) | Get Downloadable Images |

## get-download-image-by-device-type

Download an Image

Returns a link to download image. You need to provide a device type and version as path parameters.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge download-image get-download-image-by-device-type [flags]
```

**Options**

```
      --device-type string   Device type (required)
      --request string       JSON payload for request body fields
      --version string       Version (required)
```

## get-downloadable-images-by-device-type

Get Downloadable Images

Returns the downloadable images of a device type. Pass any device type as a path parameter to get the list of downloadable images.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge download-image get-downloadable-images-by-device-type [flags]
```

**Options**

```
      --device-type string   Device type (required)
      --request string       JSON payload for request body fields
```

# equinix smartview dcim-system-alert

Manage dcim-system-alert resources

Commands for managing dcim-system-alert resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-alerts](#get-alerts) | System alerts search |
| [post-alerts](#post-alerts) | System alerts search |

## get-alerts

System alerts search

This endpoint returns all system alerts in a paginated way allows narrowing returned results by submitting additional search filters. Allowed search filters: <table> <tr> <th>Property</th> <th>Operator</th> <th>Description</th> </tr> <tr> <td>/status</td> <td>=, IN</td> <td>Alert status, INACTIVE or ACTIVE</td> </tr> <tr> <td>/assetTagUid</td> <td>=, IN</td> <td>Asset tag point unique id, example: PA8A.CB-CRITICAL-DB2:tripped</td> </tr> <tr> <td>/assetTagDisplayName</td> <td>=, IN</td> <td>Active tag reading display value, example: ALARM</td> </tr> <tr> <td>/configuration/thresholdType</td> <td>=, IN</td> <td>Example: DIGITAL</td> </tr> <tr> <td>/configuration/conditionName</td> <td>=, IN</td> <td>Name given to the alarm condition. Example: ALARM</td> </tr> <tr> <td>/asset/ibx</td> <td>=, IN</td> <td>Name of the IBX for which data is being requested, example: PA8A</td> </tr> <tr> <td>/asset/assetUid</td> <td>=, IN, LIKE</td> <td>Asset unique ID, example: PA8A.CB-CRITICAL-DB2:tripped#DIGITAL:ALARM</td> </tr> <tr> <td>/activeProcessing/edgeCollectedOn</td> <td>=, >=, <=</td> <td>When tag reading was collected on source, example: 2022-09-23T13:40:53.449276Z</td> </tr> <tr> <td>/asset/assetUnderMaintenance</td> <td>=, IN</td> <td>Asset was under maintenance during alert processing, example: false</td> </tr> <tr> <td>/asset/assetType</td> <td>=, IN</td> <td>Indicates the template name for the asset, example: Circuit Breaker with Metering</td> </tr> <tr> <td>/asset/assetClassification</td> <td>=, IN</td> <td>The class of assets this asset belongs to. Asset classification is electrical or mechanical, example: Electrical</td> </tr> </table> Allowed search request sort options: - /status - /assetTagUid - /assetTagDisplayName - /configuration/thresholdType - /configuration/conditionName - /asset/ibx - /asset/assetUid - /activeProcessing/edgeCollectedOn - /asset/assetUnderMaintenance - /asset/assetType - /asset/assetClassification

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-system-alert get-alerts [flags]
```

**Options**

```
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --search-request-additional-properties string              search-request-additional-properties (JSON)
      --search-request-filter-additional-properties string       search-request-filter-additional-properties (JSON)
      --search-request-filter-and string                         Array of search conditions. (JSON array)
      --search-request-filter-or string                          Array of search conditions. (JSON array)
      --search-request-pagination-additional-properties string   search-request-pagination-additional-properties (JSON)
      --search-request-pagination-limit int                      The maximum number of items to return starting from the index denotes by the offset item. Default value for limit is 20. Upper limit is 1000
      --search-request-pagination-offset int                     Starting index of an item. First item is offset 0. Default value for offset is 0.
      --search-request-sort string                               Array of sorting conditions. (JSON array)
```

## post-alerts

System alerts search

This endpoint returns all system alerts in a paginated way allows narrowing returned results by submitting additional search filters. Allowed search filters.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-system-alert post-alerts [flags]
```

**Options**

```
      --asset-classification string   asset-classification field
      --edge-collected-on string      edge-collected-on field
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --status string                 status field
```

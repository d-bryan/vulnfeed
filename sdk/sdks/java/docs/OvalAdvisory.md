

# OvalAdvisory


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**affectedCpes** | **List&lt;String&gt;** | CPEs of the affected products. |  |
|**affectedRepository** | **String** | The repository the fix is in, for Amazon Linux&#39;s extras and livepatch, such as amzn2extra-nginx1. |  [optional] |
|**affectedResolutions** | **List&lt;OvalResolution&gt;** | Red Hat&#39;s resolution states, such as Will not fix, with their components. |  |
|**bugzillas** | **List&lt;OvalBugzilla&gt;** | Bug reports the advisory names. |  |
|**cves** | **List&lt;OvalCve&gt;** | The CVEs the advisory names. A feed may list one more than once. |  |
|**issued** | **OffsetDateTime** | When the advisory was issued, in RFC 3339; absent when the feed gives no date. |  [optional] |
|**severity** | **String** | Severity as the feed states it, such as Important or MODERATE. |  [optional] |
|**updated** | **OffsetDateTime** | When the advisory was last updated, in RFC 3339; absent when the feed gives no date. |  [optional] |




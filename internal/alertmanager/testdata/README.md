# testdata

Alertmanager webhook payloads (format version 4), shaped like what the o11y Alertmanager sends to herald:
our receiver name, our route's group key (group_by: alertname, origin) and our labels (origin, team, severity).

| File | Case |
|---|---|
| `firing.json` | one alert firing: EdgeSilent for infra-03 |
| `resolved.json` | the same group, resolved (same `groupKey` as `firing.json`, `endsAt` set) |
| `firing-many.json` | one group, three alerts: two still firing, one already resolved (status of the group: firing) |

Notes on the format:
- A firing alert has `endsAt` = `0001-01-01T00:00:00Z` (Go's zero time).
- `groupKey` identifies the alert group across notifications: the key to find herald's Slack message again.
- `status` at the top is the group's: `resolved` only when every alert in it is resolved.

Try them against a running herald:

    curl -X POST localhost:8080/v1/alerts -d @testdata/firing.json

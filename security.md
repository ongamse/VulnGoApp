# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values in this repo go into SQL through ? placeholders and DB.Query(sql, args...), never through fmt.Sprintf string building.
<!-- /harness-remediation -->

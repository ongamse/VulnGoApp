# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values in this repo reach SQL through ? placeholders and DB.Query/Prepare arguments, never fmt.Sprintf concatenation (see SafeQueryGetData).
<!-- /harness-remediation -->

# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as the user id go to the database as bound `?` arguments (`DB.Query(sql, uid)`), never through `fmt.Sprintf` into the statement.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escaping -->
### sec-template-escaping — Let html/template encode request data

Do not wrap request data in `template.HTML` or build `<script>` text in Go. Pass plain strings to the template so html/template applies HTML, attribute and JS-context encoding.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-same-origin -->
### sec-cors-same-origin — No wildcard CORS with credentials

JSON responses are same-origin by default. If cross-origin access is needed, add an explicit origin allowlist; never combine `Access-Control-Allow-Origin: *` with `Allow-Credentials: true`.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-credentials-from-env -->
### sec-credentials-from-env — Keep credentials out of config files

The database password is read from the `GOVWA_DB_PASSWORD` environment variable, not from `config/config.json`, the README or docker-compose. Rotate any credential that was previously committed.
<!-- /harness-remediation -->

# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values are passed to DB.Query as bound parameters with a constant query string, never formatted into SQL with fmt.Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escape -->
### sec-template-escape — Let html/template escape request data

Pass request or DB values to templates as plain strings and keep markup and script in the template files; do not wrap them in template.HTML or util.ToHTML.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-config-secrets-env -->
### sec-config-secrets-env — Load credentials from the environment

The database password comes from GOVWA_DB_PASSWORD via util/config LoadConfig, not from config.json, docker-compose.yml or the README.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-no-wildcard-cors -->
### sec-no-wildcard-cors — No wildcard CORS with credentials

JSON responses stay same-origin; if cross-origin access is needed, echo an explicit origin allowlist rather than Access-Control-Allow-Origin: *.
<!-- /harness-remediation -->

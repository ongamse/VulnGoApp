# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as the profile uid go to the database as bound placeholders (DB.Query(sql, uid)), never through fmt.Sprintf into the query text.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-html-template-escape -->
### sec-html-template-escape — Let html/template escape request data

Pass request-derived values to templates as plain strings and let html/template escape them in HTML, attribute and JS contexts. Do not wrap request or DB data in template.HTML or build inline script with fmt.Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-secrets-from-env -->
### sec-secrets-from-env — Load credentials from the environment

The DB password, seed user passwords and OTP are read at runtime from GOVWA_DB_PASSWORD, GOVWA_ADMIN_PASSWORD, GOVWA_USER1_PASSWORD and GOVWA_CSA_OTP, and startup fails closed when they are unset. Never commit credentials or credential hashes, and compare secrets with subtle.ConstantTimeCompare.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-same-origin -->
### sec-cors-same-origin — Keep JSON endpoints same-origin

RenderAsJson sends no Access-Control-Allow-Origin or Allow-Credentials headers. If cross-origin access is ever needed, echo the Origin header only when it matches a configured allowlist.
<!-- /harness-remediation -->

# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-db-password-env -->
### sec-db-password-env — Keep database credentials out of committed config

The DB password is read from the GOVWA_DB_PASSWORD environment variable in util/config LoadConfig, not from config/config.json or the README. Never commit a live credential, and rotate any value that already reached git history.
<!-- /harness-remediation -->

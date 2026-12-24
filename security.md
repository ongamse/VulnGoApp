# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-db-password-env -->
### sec-db-password-env — Load the database password from the environment

The DB password is not stored in config/config.json or the README. util/config.LoadConfig overrides Password from the GOVWA_DB_PASSWORD environment variable, and docker-compose passes the same variable to the app and MySQL services; supply it through env or a secrets manager and never commit it.
<!-- /harness-remediation -->

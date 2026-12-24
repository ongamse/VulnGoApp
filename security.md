# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-db-password-env -->
### sec-db-password-env — Load the database password from the environment

Do not commit the database password in config/config.json or the README. LoadConfig overrides Password from GOVWA_DB_PASSWORD, and docker-compose.yml supplies it to the services.
<!-- /harness-remediation -->

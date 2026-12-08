# Production DMS

URL: https://dms.cankonix.com
Server: 187.77.127.202
Root: /root/cankonix-node/apps/DMS

Push to main automatically runs Go tests/vet and frontend lint/build, then deploys that exact commit. Pull requests only run checks. Manual runs are available in GitHub Actions. Deployments are serialized in GitHub and on the server.

GitHub repository secrets: DMS_SSH_KEY and DMS_KNOWN_HOSTS. The dedicated SSH key uses a forced command and disables forwarding. The server does not need GitHub credentials. Releases are streamed over SSH; production secrets stay in shared/.env (mode 600).

Production uses docker-compose.prod.yml, the existing cankonix-proxy network and Traefik's letsencrypt resolver. No host ports are published. Database and uploaded files persist in dms_pgdata and dms_files volumes. Never use compose down -v on production.

Before upgrades, a database dump is saved under backups/. Releases and images are kept for rollback; monitor disk usage and retain required backups off-server. Failed container startup attempts to restore the previous application release. Database migrations are NOT automatically reversed; review migrations for backward compatibility before merging. If only the public HTTPS check fails, inspect DNS/TLS/Traefik and rerun deployment after fixing it.

Current successful release: current symlink. Bootstrap scripts deploy.sh and ssh-entrypoint.sh are installed at the root above; changes to these scripts require an administrator to copy reviewed versions to that location.

Initial admin credentials are generated in shared/.env. Retrieve ADMIN_USERNAME and ADMIN_PASSWORD through an authorized administrator SSH session and change the password after login. Do not paste credentials into logs or commit them.

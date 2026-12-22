# Security policy

## Supported versions

Security fixes go into the latest release.

## Report a vulnerability

Please do not open a public issue. Report it privately through [GitHub security advisories](https://github.com/infoma-tech/ruta/security/advisories/new). You will get an answer within a few days.

ruta renders HTML on the server and ships a small JavaScript runtime, so the most relevant reports are markup injection through component props, unsafe DOM sinks in `assets/js` and navigation to other origins.

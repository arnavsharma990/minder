---
title: minder badge create
---
## minder badge create

Create a public status badge for a profile

### Synopsis

Create a public SVG status badge for a profile.

The badge is served unauthenticated from the Minder server, so it can be
embedded in a README. Use --entity-id to scope the badge to a single entity;
otherwise it reflects the status of the whole profile.

```
minder badge create [flags]
```

### Options

```
      --entity-id string   Optional ID of the entity to scope the badge to
  -h, --help               help for create
  -o, --output string      Output format (one of json,yaml,table) (default "table")
      --profile string     Name of the profile whose status is exported
```

### Options inherited from parent commands

```
      --base-url string          Base URL of the Minder HTTP server (defaults to the gRPC host)
      --config string            Config file (default is $PWD/config.yaml)
      --grpc-host string         Server host (default "api.custcodian.dev")
      --grpc-insecure            Allow establishing insecure connections
      --grpc-port int            Server port (default 443)
      --identity-client string   Identity server client ID (default "minder-cli")
      --identity-url string      Identity server issuer URL (default "https://auth.custcodian.dev")
  -j, --project string           ID of the project
  -v, --verbose                  Output additional messages to STDERR
```

### SEE ALSO

* [minder badge](minder_badge.md)	 - Manage public status badges


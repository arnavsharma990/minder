---
title: minder badge
---
## minder badge

Manage public status badges

### Synopsis

Create, list and delete public SVG status badges for profiles.

Badges are served unauthenticated from the Minder server so they can be
embedded in a README. Delete a badge to revoke it.

```
minder badge [flags]
```

### Options

```
      --base-url string   Base URL of the Minder HTTP server (defaults to the gRPC host)
  -h, --help              help for badge
  -j, --project string    ID of the project
```

### Options inherited from parent commands

```
      --config string            Config file (default is $PWD/config.yaml)
      --grpc-host string         Server host (default "api.custcodian.dev")
      --grpc-insecure            Allow establishing insecure connections
      --grpc-port int            Server port (default 443)
      --identity-client string   Identity server client ID (default "minder-cli")
      --identity-url string      Identity server issuer URL (default "https://auth.custcodian.dev")
  -v, --verbose                  Output additional messages to STDERR
```

### SEE ALSO

* [minder](minder.md)	 - Minder controls the hosted minder service
* [minder badge create](minder_badge_create.md)	 - Create a public status badge for a profile
* [minder badge delete](minder_badge_delete.md)	 - Delete (revoke) a status badge
* [minder badge list](minder_badge_list.md)	 - List status badges


---
title: minder badge delete
---
## minder badge delete

Delete (revoke) a status badge

### Synopsis

Delete a public status badge.

The badge URL stops working immediately, so this also revokes access to the
shared status.

```
minder badge delete <badge-id> [flags]
```

### Options

```
  -h, --help   help for delete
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


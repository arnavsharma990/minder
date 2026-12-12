---
title: Status badges
sidebar_position: 45
---

# Status badges

Minder can export the status of a profile as a small SVG badge, so the result
of policy evaluation can be embedded in a README or dashboard. The badge is
served by the Minder HTTP server and is readable **without authentication**,
which is what makes it embeddable. Only the status is exposed: no repository
contents, rule outputs, or other project data.

A badge is identified by an unguessable UUID and can be deleted at any time to
revoke it.

## Creating a badge

```bash
# Badge for the whole profile
minder badge create --profile security-baseline

# Badge scoped to a single entity
minder badge create --profile security-baseline --entity-id <entity-id>
```

`minder` prints the badge URL. By default it is derived from the configured
gRPC host, since both services share a host in hosted deployments. Use
`--base-url` when the HTTP server is reachable at a different address, for
example `http://localhost:8080` in local development.

## Embedding a badge

```markdown
![Minder status](https://api.example.com/badge/123e4567-e89b-12d3-a456-426614174000.svg)
```

## Listing and deleting badges

```bash
minder badge list
minder badge delete <badge-id>
```

Deleting a badge revokes it: the URL immediately stops working.

## Status values

| Status    | Meaning                                                  |
|-----------|----------------------------------------------------------|
| `passing` | All evaluated rules passed.                              |
| `failing` | At least one evaluated rule failed.                       |
| `error`   | At least one rule evaluation errored.                     |
| `pending` | No evaluation has completed yet.                         |
| `skipped` | The evaluation was skipped.                              |

For a profile-wide badge, the status comes from the profile status. For an
entity-scoped badge, it is aggregated from the latest evaluation results of
that entity, with errors taking precedence over failures, and failures over
passes.

## Permissions

Badges are project resources:

- viewing and listing badges requires the project `viewer` role;
- creating and deleting badges requires the `editor` role (or the
  `policy_writer` role used for policy management).

The public badge endpoint itself is intentionally unauthenticated, so treat
the badge URL as a shareable secret: anyone with the URL can read the status.

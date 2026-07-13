# rbac-from-commands

Derives Kubernetes RBAC from kubectl commands in a remediation plan.

Parses each command in the plan, determines the exact API operations it makes, and generates minimal RBAC rules with correct K8s constraints.

## What it catches

- **Missing subresources** — `kubectl scale` needs `deployments/scale`, not `deployments`
- **Broken resourceNames** — `list`/`watch` verbs can't be restricted by `resourceNames` in K8s RBAC
- **Auto-generated names** — `rollout undo` lists replicasets by label, not by name
- **Over-provisioning** — permissions granted that no command actually needs

## Build & Run

```bash
go build -o rbac-from-commands .
./rbac-from-commands <analysis-result.json>
```

## Supported commands

| kubectl pattern | API operations derived |
|---|---|
| `get <res> <name>` | `get` with resourceNames |
| `get <res>` / `get <res> -l ...` | `list` without resourceNames |
| `logs deploy/<name>` | `list` pods + `get` pods/log |
| `patch <res> <name>` | `patch` with resourceNames |
| `delete <res> <name>` | `delete` with resourceNames |
| `scale <res> <name>` | `get` + `update` on `<res>/scale` |
| `rollout status <res>/<name>` | `get` + `watch` on `<res>`, `list` + `watch` on replicasets |
| `rollout undo <res>/<name>` | `patch` on `<res>`, `get` + `list` on replicasets |
| `rollout restart <res>/<name>` | `patch` with resourceNames |
| `exec <pod> -- ...` | `get` pods + `create` pods/exec |
| `describe <res> <name>` | `get` with resourceNames |

## Example

Input: a remediation plan for PostgreSQL connection exhaustion with `kubectl scale` (see `examples/postgres-connection-exhaustion.json`).

```
$ ./rbac-from-commands examples/postgres-connection-exhaustion.json
```

Option 2 uses `kubectl scale deployment -n payments payments-api --replicas=1`, which the tool correctly maps to `get` + `update` on `deployments/scale`:

```
Commands (10 total):
  [mutation  ] kubectl scale deployment -n payments payments-api --repli...  → get apps/deployments/scale [payments-api]
  [mutation  ] kubectl scale deployment -n payments payments-api --repli...  → update apps/deployments/scale [payments-api]
  ...

Derived RBAC:
  namespaceScoped:
    namespace: payments
    apigroups:
        - apps
    resources:
        - deployments/scale
    resourcenames:
        - payments-api
    verbs:
        - get
        - update
```

The diff shows the input RBAC was missing `deployments/scale` entirely and had constraint violations:

```
Diff:
  MISSING (commands need these but input RBAC does not grant them):
    apps/deployments/scale [get]
    apps/deployments/scale [update]
  OVER-GRANTED (input RBAC grants these but no command needs them):
    /endpoints [get]
    /endpoints [list]
    /endpoints [watch]
    /events [get]
    /events [list]
    /events [watch]
    /services [get]
    /services [list]
    /services [watch]
    apps/deployments [patch]
    apps/replicasets [get]
    apps/replicasets [patch]
    ...
  RBAC CONSTRAINT ISSUES:
    apps/deployments,replicasets: verb "list" cannot be restricted by resourceNames [payments-api]
    apps/deployments,replicasets: verb "watch" cannot be restricted by resourceNames [payments-api]
```

Full output: `examples/postgres-connection-exhaustion.output.txt`

## Output sections

For each remediation option:
1. **Commands** — each kubectl command mapped to its API operations
2. **Derived RBAC** — minimal rules with correct constraints
3. **Existing RBAC** — what the input file contained
4. **Diff**:
   - **MISSING** — commands need these but input RBAC does not grant them (will cause permission errors)
   - **OVER-GRANTED** — input RBAC grants these but no command needs them
   - **RBAC CONSTRAINT ISSUES** — structural problems like `list`/`watch` paired with `resourceNames`

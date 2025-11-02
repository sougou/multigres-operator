---
title: Multigres Operator proposed CRDs from Sugu & Deepthi
---

## Summary

This is a skeletal CRD spec, mainly to represent structural relationships between the various components.

Components can have the following deployment options:
 - Unmanaged: The component is already deployed, we just point to it,
 - Managed: We deploy the component based on the spec provided in the CRD.
 - Default Managed: We deploy the component based on hardcoded values in the operator.
 - Not deployed: We don't deploy the component.

 There are two significant properties to the specs below:
 - A shard can point at a ShardTemplate, which will cause everything from that template to be expanded locally within the shard. Individual values can be overridden after the expansion. You can also choose not to use a template at all, and specify the entire shard structure under the shard.
 - MultiGateway does not use a template. Instead, it uses a formula that depends on the number of poolers deployed within each cell. You can choose to micromanage the resources of the MultiGateways, in which case, they would be per-cell.

 There are no templates for topo servers and multiAdmins. The operator will have hardcoded values if resources are not specified for them. Also, the user can choose not to deploy a multiAdmin by simply omitting it from the spec.

### CRD Relationships

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          MultigresCluster                                   │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │ • imageSetRef ───────────────────────────────┐                        │  │
│  │ • globalTopoServer                           │                        │  │
│  │ • multiAdmin                                 │                        │  │
│  │ • multiGateway                               │                        │  │
│  │                                              │                        │  │
│  │ databases[]                                  │                        │  │
│  │   └─> tableGroups[]                          │                        │  │
│  │         └─> shards[]                         │                        │  │
│  │               ├─> name: "0-z"                │                        │  │
│  │               ├─> shardTemplateRef ──────────┼────────┐               │  │
│  │               └─> overrides (optional)       │        │               │  │
│  │                     └─> cells[]              │        │               │  │
│  │                           └─> cell           │        │               │  │
│  └──────────────────────────────────────────────┼────────┼───────────────┘  │
└─────────────────────────────────────────────────┼────────┼──────────────────┘
                                                  │        │
                        ┌─────────────────────────┘        │
                        │                                  │
                        ▼                                  ▼
        ┌───────────────────────────┐         ┌─────────────────────────┐
        │   MultigresImageSet       │         │   ShardTemplate         │
        ├───────────────────────────┤         ├─────────────────────────┤
        │ name: "latest"            │         │ name: "default-ha"      │
        ├───────────────────────────┤         ├─────────────────────────┤
        │ • imagePullPolicy         │         │ cells[]                 │
        │ • imagePullSecrets        │         │   ├─> cell ─────────────┼──┐
        │ • multiGateway image      │         │   ├─> localTopoServer   │  │
        │ • multiOrch image         │         │   ├─> replicaSet        │  │
        │ • multiPooler image       │         │   │     ├─> replicas    │  │
        │ • multiAdmin image        │         │   │     ├─> multiPooler │  │
        │ • postgres image          │         │   │     ├─> pgctld      │  │
        └───────────────────────────┘         │   │     └─> postgres    │  │
                                              │   └─> multiOrch         │  │
                                              └─────────────────────────┘  │
                                                                           │
                                                                           ▼
                                                              ┌─────────────────────┐
                                                              │  MultigresCell      │
                                                              ├─────────────────────┤
                                                              │ name: "us-east-1a"  │
                                                              ├─────────────────────┤
                                                              │ • zone/region info  │
                                                              └─────────────────────┘

Legend:
  ───> : References (via name/ref)
  └─>  : Contains/Has (composition)
```

#### Key Relationships:

1. **MultigresCluster** (root resource)
   - References **MultigresImageSet** via `imageSetRef`
   - Contains multiple **databases**
   - Each database contains **tableGroups**
   - Each tableGroup contains **shards**

2. **Shard**
   - References **ShardTemplate** via `shardTemplateRef`
   - Can override template values per-cell via `overrides.cells[]`
   - Overrides reference **MultigresCell** via `cell` name

3. **ShardTemplate**
   - Contains per-cell configurations in `cells[]`
   - Each cell config references **MultigresCell** via `cell` name
   - Defines `replicaSet` (multiPooler, pgctld, postgres)
   - Defines `multiOrch` orchestrator

4. **MultigresImageSet**
   - Standalone resource defining all container images
   - Referenced by MultigresCluster

5. **MultigresCell**
   - Standalone resource defining cloud topology (zone/region)
   - Referenced by both ShardTemplate and shard overrides

### User Managed CR: MultigresCluster

```yaml
apiVersion: multigres.com/v1alpha1
kind: MultigresCluster
metadata:
  name: example-multigres-cluster
  namespace: example
spec:

  # imageSetRef points at MultigresImageSet
  imageSetRef: "latest"

  # Can be managed, default managed parameters, or unmanaged
  globalTopoServer:
    rootPath: "/multigres/global"

  # Can be default, or specified.
  # If there is no entry, do not launch multiAdmin.
  multiAdmin: {}

  # multiGateway resources are calculated as the sum of all multiPooler resources
  # per cell. The total numbers are divided by the number of replicasPerCell.
  # This would make the total gateway resources match the multiPooler resources.
  # Finally, the resources are multiplied by the resourceMultiplier, which will
  # allow us to fine tune the resources based on actual usage.
  # You can optionally specify the exact resource requirements for each cell.
  multiGateway:
    replicasPerCell: 1
    resourceMultiplier: 1.0

  databases:
    - name: "production_db"
      spec:
        tableGroups:
          # Typical definition of a tableGroup
          - name: "default"
            shards:
              - name: "0-z"
                shardTemplateRef: "default-ha"

          # A tableGroup where shards use different templates
          - name: "orders_tg"
            shards:
              - name: "0-8"
                shardTemplateRef: "pico-ha"
              - name: "8-z"
                shardTemplateRef: "large-ha"

          # A tableGroup that overrides specific ShardTemplate values
          - name: "analytics_tg"
            shards:
              - name: "0-z"
                shardTemplateRef: "default-ha"
                overrides:
                  cells:
                    # Overrides are per-cell
                    - cell: "us-east-1a"
                      # Override specific values here
                      dataVolumeClaimTemplate:
                        resources:
                          requests:
                            storage: "1000Gi"
                      postgres:
                        resources:
                          requests:
                            cpu: "4"

          # A tableGroup that does not use a ShardTemplate
          - name: "custom_tg"
            shards:
              - name: "0-z"
                overrides:
                  # Expand entire ShardTemplate here

# --- Status ---
status:
  # Iterate as needed
```

### User Managed CR: ShardTemplate

```yaml
# This defines a reusable template named "standard-ha".
# It contains specifications for how a shard is deployed.
apiVersion: multigres.com/v1alpha1
kind: ShardTemplate
metadata:
  name: "standard-ha"
  namespace: example
spec:
  # This is the only element for now, but the strucuture allows us
  # to add other elements later.
  cells:
    - cell: "us-east-1a"

      # The local toposerver follows the same pattern as the global toposerver.
      # Can be managed, default managed, or unmanaged.
      localTopoServer:
        rootPath: "/multigres/us-east-1a"

      replicaSet:
        replicas: 3
        # Also include other specs like affinity, etc.
        multiPooler:
          # ...
        pgctld:
          # ...
        postgres:
          # ...

      # --- Template for MultiOrch ---
      multiOrch:
        replicas: 1 # There is no use case for more than one replica right now
        resources:
          # ...

    - cell: "us-east-1b"
      # Similar to us-east-1a
```

### User Managed CR: MultigresCell

```yaml
apiVersion: multigres.com/v1alpha1
kind: MultigresCell
metadata:
  name: "us-east-1a"
  namespace: example
spec:
  # A cell can point to a zone or a region.
  # These are cloud-specific settings.
```

### User Managed CR: MultigresImageSet

```yaml
apiVersion: multigres.com/v1alpha1
kind: MultigresImageSet
metadata:
  name: "latest"
  namespace: example
spec:
    imagePullPolicy: "IfNotPresent"
    imagePullSecrets:
      - name: "my-registry-secret"
    multiGateway: "multigres/multigres:latest"
    multiOrch: "multigres/multigres:latest"
    multiPooler: "multigres/multigres:latest"
    multiAdmin: "multigres/multigres:latest"
    postgres: "postgres:15.3"
```

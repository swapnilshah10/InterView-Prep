# Infrastructure Deep Dive (Kubernetes, Docker, IaC)

## Kubernetes — Every Object You Need to Know

### Core Workload Objects

**Pod** — smallest deployable unit
```yaml
apiVersion: v1
kind: Pod
spec:
  containers:
  - name: payment-service
    image: myregistry/payment:v1.2.3
    resources:
      requests:           # scheduler uses this for placement
        cpu: "500m"       # 0.5 CPU
        memory: "512Mi"
      limits:             # enforced hard limit (OOM kill on memory, throttle on CPU)
        cpu: "2000m"      # 2 CPU
        memory: "1Gi"
    env:
    - name: DB_PASSWORD
      valueFrom:
        secretKeyRef:
          name: db-credentials
          key: password
```

**Deployment** → manages ReplicaSets → manages Pods
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payment-service
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1    # max pods unavailable during update
      maxSurge: 1          # max pods above desired during update
  selector:
    matchLabels:
      app: payment-service
  template:
    metadata:
      labels:
        app: payment-service
    spec:
      containers:
      - name: payment-service
        image: myregistry/payment:v1.2.3
        livenessProbe:
          httpGet: { path: /health/live, port: 8080 }
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet: { path: /health/ready, port: 8080 }
          periodSeconds: 5
```

**StatefulSet** — for stateful apps (DBs, Kafka, etc.)
```
Stable network identity: pod-0, pod-1, pod-2 (not random names like Deployment)
Stable storage: PVC bound to specific pod, not reassigned
Ordered: scaling and updates are sequential (pod-0 before pod-1)
Headless service: DNS per pod (pod-0.service.namespace.svc.cluster.local)
```

**DaemonSet** — one pod per node
```
Use cases: log collection (Promtail/Fluentd), metrics (Node Exporter), network plugins, security agents
```

### Service Types
```yaml
ClusterIP (default):
  Internal-only. Stable IP. Load balanced to matching pods.
  DNS: service-name.namespace.svc.cluster.local

NodePort:
  Expose service on every node's port (30000-32767)
  External: any node IP:nodePort → service → pod
  Not for production (port management nightmare)

LoadBalancer:
  Cloud provider creates external load balancer
  GCP: creates Cloud Load Balancer with external IP
  AWS: creates ELB/NLB
  Production standard for external services.

ExternalName:
  DNS CNAME to external service
  No proxy, just DNS mapping
  Use for: legacy external service, cross-namespace references
```

### Ingress
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  annotations:
    nginx.ingress.kubernetes.io/proxy-read-timeout: "60"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  tls:
  - hosts: [api.blinkx.com]
    secretName: blinkx-tls
  rules:
  - host: api.blinkx.com
    http:
      paths:
      - path: /payments
        pathType: Prefix
        backend:
          service: { name: payment-service, port: { number: 80 } }
      - path: /orders
        pathType: Prefix
        backend:
          service: { name: order-service, port: { number: 80 } }
```

### HPA (Horizontal Pod Autoscaler)
```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: payment-service
  minReplicas: 3
  maxReplicas: 50
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70    # scale when avg CPU > 70%
  - type: Pods
    pods:
      metric:
        name: http_requests_per_second  # custom metric from Prometheus
      target:
        type: AverageValue
        averageValue: "1000"      # scale when >1000 RPS per pod
```

### KEDA (Event-Driven Autoscaling)
```yaml
# Scale payment consumer based on Kafka consumer lag
apiVersion: keda.sh/v1alpha1
kind: ScaledObject
spec:
  scaleTargetRef:
    name: payment-consumer
  minReplicaCount: 1
  maxReplicaCount: 30
  triggers:
  - type: kafka
    metadata:
      bootstrapServers: kafka:9092
      consumerGroup: payment-processor
      topic: payments
      lagThreshold: "1000"   # one replica per 1000 messages of lag
```

### Resource Management — Critical Details
```
requests: scheduler uses this to find a node with enough free capacity
          pod guaranteed this amount
limits:   hard enforcement
          CPU: throttled if exceeds (not killed)
          Memory: OOM killed if exceeds

Best practices:
  Set requests accurately (profile your app)
  Set memory limit = 1.5× typical usage (allow spikes, prevent OOM cascades)
  Set CPU limit = 2-4× requests (allow bursting, prevent noisy neighbor)
  
Quality of Service classes:
  Guaranteed: requests == limits (gets priority, not killed on memory pressure)
  Burstable: requests < limits (gets lower priority)
  BestEffort: no requests/limits set (first to be evicted, don't do this)
```

### Pod Disruption Budget (PDB)
```yaml
# Ensure at least 2 replicas available during rolling updates / node drains
apiVersion: policy/v1
kind: PodDisruptionBudget
spec:
  minAvailable: 2    # OR maxUnavailable: 1
  selector:
    matchLabels:
      app: payment-service
```

### Node Affinity and Taints
```yaml
# Schedule payment service only on high-memory nodes
affinity:
  nodeAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      nodeSelectorTerms:
      - matchExpressions:
        - key: node-type
          operator: In
          values: [high-memory]

# Dedicated nodes for critical services (taint node, tolerate in pod)
# Node: kubectl taint nodes node1 dedicated=payments:NoSchedule
tolerations:
- key: dedicated
  operator: Equal
  value: payments
  effect: NoSchedule
```

### Kubernetes RBAC
```yaml
# ServiceAccount → Role → RoleBinding

# Role: what can be done
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
rules:
- apiGroups: [""]
  resources: ["secrets"]
  verbs: ["get", "list"]
  resourceNames: ["db-credentials"]  # restrict to specific secret

# RoleBinding: who gets the role
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
subjects:
- kind: ServiceAccount
  name: payment-service
  namespace: production
roleRef:
  kind: Role
  name: secret-reader
```

---

## Docker Multi-Stage Builds

```dockerfile
# Stage 1: Build (large image with build tools)
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /app
COPY pom.xml .
RUN mvn dependency:go-offline   # cache dependencies layer
COPY src ./src
RUN mvn package -DskipTests

# Stage 2: Runtime (small image, no build tools)
FROM eclipse-temurin:21-jre-alpine
WORKDIR /app
RUN addgroup -S appgroup && adduser -S appuser -G appgroup  # non-root user
COPY --from=build /app/target/payment-service.jar app.jar
USER appuser                      # run as non-root
EXPOSE 8080
ENTRYPOINT ["java", "-XX:+UseZGC", "-jar", "app.jar"]
```

```dockerfile
# Go multi-stage (even cleaner — binary has no runtime deps)
FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o server ./cmd/server

FROM scratch    # empty base image — smallest possible
COPY --from=build /app/server /server
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
EXPOSE 8080
ENTRYPOINT ["/server"]
```

---

## Terraform Basics

### Key Concepts
```hcl
# Provider configuration
terraform {
  required_providers {
    google = { source = "hashicorp/google", version = "~> 5.0" }
  }
  backend "gcs" {
    bucket = "my-terraform-state"
    prefix = "production"
  }
}

# Resource: actual infrastructure
resource "google_container_cluster" "primary" {
  name     = "production-cluster"
  location = "asia-south1"
  
  node_config {
    machine_type = "e2-standard-4"
    disk_size_gb = 100
  }
  
  initial_node_count = 3
}

# Data source: read existing infrastructure
data "google_secret_manager_secret_version" "db_password" {
  secret = "db-password"
}

# Output: expose values
output "cluster_endpoint" {
  value     = google_container_cluster.primary.endpoint
  sensitive = false
}
```

### Terraform Workflow
```
terraform init      # download providers, configure backend
terraform plan      # show what will change (ALWAYS review before apply)
terraform apply     # make changes (asks confirmation)
terraform destroy   # destroy all managed resources

State management:
  Never modify state manually
  Use remote backend (GCS/S3) for team sharing
  Lock state during operations (prevent concurrent applies)
```

---

## GitOps (ArgoCD)

### What GitOps Is
```
Git = source of truth for cluster state
ArgoCD watches Git repo → applies changes automatically
Commit to Git → ArgoCD detects → syncs to cluster

Benefits:
  Audit trail: all changes visible in Git history
  Rollback: revert Git commit → ArgoCD reverts cluster
  Drift detection: ArgoCD alerts when cluster drifts from Git state
```

### ArgoCD Application
```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: payment-service
  namespace: argocd
spec:
  project: production
  source:
    repoURL: https://github.com/myorg/k8s-config
    targetRevision: main
    path: services/payment-service
  destination:
    server: https://kubernetes.default.svc
    namespace: production
  syncPolicy:
    automated:
      prune: true      # delete resources removed from Git
      selfHeal: true   # fix manual cluster changes automatically
    syncOptions:
    - CreateNamespace=true
```

### CI/CD Pipeline (Complete Flow)
```
Developer pushes code → GitHub
  → GitHub Actions: 
      1. Run tests (unit + integration)
      2. Build Docker image
      3. Push to Artifact Registry (tag: git SHA)
      4. Update image tag in k8s-config repo (kustomize patch)
  → ArgoCD detects k8s-config repo change
      5. Apply new Deployment (rolling update)
      6. Wait for rollout success (readiness probes)
      7. Notify Slack: "payment-service v1.2.3 deployed to production"

On failure:
  Deployment rollout fails (new pod not passing readiness probe)
  → Kubernetes automatically rolls back to previous ReplicaSet
  → ArgoCD marks sync as failed
  → Alert fires
```

---

## Service Mesh (Istio)

### What Istio Does Automatically
```
Without code changes, for every service in the mesh:
  ✓ mTLS between all services (certificate management automatic via SPIFFE/SPIRE)
  ✓ Metrics: request rate, error rate, latency per service pair (Prometheus format)
  ✓ Distributed traces (W3C TraceContext headers injected by Envoy)
  ✓ Access logs (every request logged by sidecar)
  ✓ Traffic management: canary, circuit breaking, retries, timeouts

Cost:
  Sidecar overhead: ~50ms CPU + ~50MB RAM per pod
  Latency: ~1ms added per hop (L7 proxy)
```

### Istio Traffic Management
```yaml
# Canary: 90% to v1, 10% to v2
apiVersion: networking.istio.io/v1alpha3
kind: VirtualService
spec:
  hosts: [payment-service]
  http:
  - route:
    - destination: { host: payment-service, subset: v1 }
      weight: 90
    - destination: { host: payment-service, subset: v2 }
      weight: 10

# Circuit breaker
apiVersion: networking.istio.io/v1alpha3
kind: DestinationRule
spec:
  host: bank-api-service
  trafficPolicy:
    outlierDetection:
      consecutiveGatewayErrors: 5      # open circuit after 5 consecutive errors
      interval: 30s
      baseEjectionTime: 30s            # eject for 30s
      maxEjectionPercent: 50           # max 50% of hosts ejected
```

---

## GCP Services (Your Stack)

### Cloud Run vs GKE
```
Cloud Run: serverless containers
  ✓ Zero ops (no node management)
  ✓ Scale to zero (cost savings for low-traffic)
  ✓ HTTP/gRPC only
  ✗ Cold start (1-2s for Java, 100ms for Go)
  ✗ No stateful workloads, no Kafka consumers (no persistent connections)
  Use: stateless HTTP services, webhooks, batch triggers

GKE: managed Kubernetes
  ✓ Full control, any workload
  ✓ Kafka consumers, WebSockets, cron jobs, stateful sets
  ✗ Node management (even with Autopilot: cost management)
  ✗ More ops complexity
  Use: microservices platform, anything not fitting Cloud Run
```

### Cloud SQL vs Spanner vs Bigtable
```
Cloud SQL: managed PostgreSQL/MySQL
  Single region, up to 96 vCPU, 624 GB RAM
  Read replicas for scale
  Use: standard OLTP (your current stack)

Cloud Spanner: globally distributed SQL
  Unlimited scale, external consistency
  $0.90/node/hour (expensive!)
  Use: financial data needing global consistency, >10TB, global users

Bigtable: wide-column NoSQL (HBase compatible)
  Petabyte scale, ~6ms read latency
  No indexes (must design for access pattern)
  Use: time-series, IoT, audit logs, ML features at scale
```

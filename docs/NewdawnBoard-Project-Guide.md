# NewdawnBoard Project Guide

**Full project, architecture, startup, and GitHub Actions overview**  
Repository: `narendra1416/newdawn-board`  
Prepared: 2026-12-03

## 1. Executive summary

NewdawnBoard is a small full-stack project and task tracker. It demonstrates a
React browser interface calling a Go REST API, which reads and writes
PostgreSQL. The same application can run with Docker Compose on a developer
machine or as a Helm release on Minikube. Argo CD watches Git and reconciles
the Kubernetes resources. GitHub Actions validates code, builds and publishes
container images, commits image tags to Git, and asks Argo CD to sync.

The project is intentionally a learning-sized example: it has no user
authentication, no users table, and no cache or message queue. Prometheus
instrumentation and a `/metrics` API route remain in the Go backend, but the
Prometheus/Grafana Kubernetes installation was removed to reduce Minikube disk
and resource use.

### Current cluster snapshot

At the time this guide was prepared, both Argo CD Applications
(`newdawnboard-platform` and `newdawnboard`) were Synced and Healthy. The
frontend, backend, and PostgreSQL pods were running. PostgreSQL's 2 GiB PVC was
Bound. The `monitoring` namespace and its Prometheus/Grafana installation were
absent. The frontend is a NodePort Service on port `30080`.

The old temporary browser tunnel was stopped. Use the access command in
Section 7 to create a fresh URL; that URL is temporary and changes between
runs.

## 2. Why this project exists

The application provides a concrete example of several connected concepts:

- A React single-page application with a dashboard, project page, task list,
  and draggable Kanban board.
- A REST API that validates inputs and performs parameterized PostgreSQL
  queries.
- A relational schema with projects, tasks, status/priority constraints,
  indexes, timestamps, and initial demo data.
- Container images for the frontend and backend, with PostgreSQL as a separate
  service.
- A Helm chart that describes the Kubernetes Deployments, Services,
  StatefulSet, ConfigMap, and persistent database storage.
- An Argo CD app-of-apps pattern that keeps the Kubernetes desired state in Git.
- A DevSecOps pipeline that gates image publication on quality, security,
  dependency, and test jobs.

The educational point is the end-to-end wiring: browser -> frontend -> Go API
-> PostgreSQL, plus GitHub Actions -> image registry/Git -> Argo CD -> Minikube.
It is a demo rather than a production-ready issue tracker: authentication,
authorization, database migrations, backups, TLS, and production-grade secrets
management are not implemented here.

## 3. Architecture

### Delivery and runtime flow

```text
Developer pushes to main
  -> GitHub Actions runs quality, security, dependency, and test gates
  -> builds and pushes frontend/backend images to Docker Hub
  -> commits the new SHA image tags into deploy/helm/newdawnboard/values.yaml
  -> a self-hosted runner on the Minikube host applies the Argo root Application
  -> Argo CD reads the Git repository and syncs the NewdawnBoard Helm release

Browser -> React frontend -> Go REST API -> PostgreSQL PVC
```

### Main runtime pieces

| Component | Purpose | Kubernetes exposure |
|---|---|---|
| React frontend | Dashboard and project/task UI; serves the built Vite app | NodePort Service, port 30080 |
| Go backend | JSON API, database access, health and metrics endpoints | ClusterIP Service, port 8080 |
| PostgreSQL | Persists projects and tasks | StatefulSet + 2 GiB PVC; ClusterIP port 5432 |
| Argo CD | Watches Git and syncs the root and application manifests | Runs in namespace `argocd` |
| Docker Hub | Stores versioned frontend/backend images | External registry |
| GitHub Actions | Runs CI/CD and updates image tags | GitHub-hosted CI; self-hosted Minikube deployment runner |

### Frontend-to-backend request path

The browser sends API requests under `/api`, for example
`/api/tasks?project_id=1`. Vite's proxy removes the `/api` prefix and forwards
the request to the Go route `/tasks`. In Docker Compose the frontend preview
uses the Compose service name `backend`; in the local Vite development server
the proxy target is `localhost:8080`. Kubernetes uses the frontend container
and the cluster-internal backend Service.

### Database and API model

- `projects`: integer ID, name, optional description, owner ID, creation time.
- `tasks`: integer ID, title, optional description, project ID, optional
  assignee ID, status, priority, optional due date, created/updated times.
- Allowed statuses: `todo`, `in_progress`, `blocked`, `done`.
- Allowed priorities: `low`, `medium`, `high`.
- A task references its project with `ON DELETE CASCADE`.
- There is no users table. `owner_id` and `assignee_id` are simple integer
  labels, not foreign keys or authenticated identities.
- SQL initialization runs only when PostgreSQL initializes an empty data
  directory/PVC. Updating the SQL files does not rerun them on an existing
  database volume.

## 4. Technology stack and important design decisions

- **Frontend:** React 18, React Router, TanStack Query, Vite, Tailwind CSS,
  Vitest, Testing Library, ESLint.
- **Backend:** Go 1.22 module, Gin, `lib/pq`, Prometheus client library.
- **Database:** PostgreSQL 16 Alpine image.
- **Local orchestration:** Docker Compose and a named PostgreSQL volume.
- **Kubernetes:** Minikube, Helm v3 chart, Argo CD Applications.
- **CI/CD:** GitHub Actions reusable workflows, Docker Hub, self-hosted Linux
  runner for SonarQube and deployment to the local Minikube context.

The Dockerfiles use separate build/runtime stages. The Go runtime is a
non-root Distroless image; the frontend runtime serves static Vite build output
with `vite preview`. The Helm chart uses readiness/liveness/startup probes and
small resource requests/limits for the app containers.

## 5. Repository file-by-file guide

The original repository snapshot had **76 Git-tracked project files**. The
guide and PDF are documentation deliverables added afterward. The inventory
below describes every tracked application file in that snapshot. It
deliberately excludes generated or machine-local content such as `frontend/node_modules`,
`frontend/dist`, `.git`, and the local `actions-runner/` installation. Those
folders are not application source and are ignored/untracked.

### Root files (6)

| File | Why it exists |
|---|---|
| `.env.example` | Safe local template for Compose database credentials and host/container ports. Copy to ignored `.env`; do not commit real secrets. |
| `.gitignore` | Excludes `.env`, dependency/build output, local runner installation, and local scratch files from Git. |
| `Makefile` | Shortcuts for setup, compose up/down, logs, status, reset, and smoke checks. `make reset` deletes the Compose database volume. |
| `README.md` | Main quick-start, GitOps, Minikube, Argo CD, and architecture documentation. |
| `docker-compose.yml` | Starts PostgreSQL, backend, and frontend locally; mounts the database volume and SQL init scripts. |
| `sonar-project.properties` | Defines the SonarQube project key/name and the backend/frontend source roots. |

### GitHub Actions workflows (13)

| File | Why it exists |
|---|---|
| `.github/workflows/devsecops-ci.yml` | Main orchestrator. On `main` pushes it calls quality/security/test jobs, builds images, updates GitOps tags, then deploys. Manual dispatch skips CI/build and runs deployment. |
| `.github/workflows/code-quality.yml` | Reusable quality/SAST-style checks: frontend install/lint and Go format/vet. |
| `.github/workflows/code-test.yml` | Reusable frontend Vitest and backend Go test job. |
| `.github/workflows/secret-scanning.yml` | Reusable Gitleaks scan over repository history. |
| `.github/workflows/dependency-scanning.yml` | Reusable Go vulnerability and npm audit checks; also attempts to upload a Go report artifact. |
| `.github/workflows/docker-scanning.yml` | Reusable Dockerfile lint and Trivy image vulnerability scan for frontend/backend. |
| `.github/workflows/sonar-scanning.yml` | Reusable SonarQube analysis; runs on a self-hosted Linux x64 runner. |
| `.github/workflows/docker-build-push.yml` | Reusable matrix build/push of frontend and backend images tagged with commit SHA and `latest`. |
| `.github/workflows/update-image.yml` | Reusable and manually dispatchable job that writes the commit SHA into Helm image tags and pushes the GitOps commit. |
| `.github/workflows/deploy-k8s-cluster.yml` | Reusable and manually dispatchable Minikube/Argo CD deployment job. It guards the Kubernetes context and waits for app health. |
| `.github/workflows/ci.yml` | Separate manually dispatchable frontend/backend lint and test workflow; useful for on-demand checks. |
| `.github/workflows/matrix.yml` | Separate manually dispatchable Go format/vet matrix across Go versions. |
| `.github/workflows/dast.yml` | Reusable OWASP ZAP baseline scan against an already-running local application. It is not currently called by the main `devsecops-ci.yml` workflow. |

#### The main CI/CD sequence

**On a push to `main`:**

1. `code-quality`, `secret-scan`, `dependency-scan`, `docker-scan`,
   `SonarQube-Scan`, and `Code-Tests` run as parallel reusable jobs.
2. `docker-build-and-Push` waits for all six gates to succeed.
3. The Docker workflow builds frontend and backend images and pushes both the
   SHA tag and `latest` tag to Docker Hub.
4. `update-gitops-images` writes the triggering commit SHA into the frontend
   and backend image tags in `deploy/helm/newdawnboard/values.yaml`, then pushes
   a `[skip ci]` Git commit to avoid another CI cycle.
5. `deploy-k8s-cluster` runs on the self-hosted Linux runner. It verifies the
   active context is exactly `minikube`, checks Argo CD, applies the root
   Application, and waits for the root and NewdawnBoard Applications to be
   Synced and Healthy.
6. Argo CD independently watches `main` and reconciles the Helm release.

**On manual `workflow_dispatch` of the main workflow:** CI/build/tag-update
jobs are skipped; the deployment workflow runs against the current GitOps
state. The standalone `update-image.yml` can also be manually run, but it does
not build an image; only use it when the image for that SHA already exists in
Docker Hub.

**Separate workflows:** `ci.yml` and `matrix.yml` are manual tools. The DAST
workflow is reusable but not part of the main job graph. The standalone
deployment and image-update workflows remain available through
`workflow_dispatch`.

#### Required GitHub configuration

| Setting | Type | Purpose |
|---|---|---|
| `DOCKERHUB_USERNAME` | Repository variable | Docker Hub account used for image names |
| `DOCKERHUB_TOKEN` | Repository secret | Push images to Docker Hub |
| `SONAR_TOKEN` | Repository secret | Authenticate SonarQube analysis |
| `SONAR_HOST_URL` | Repository secret | Reach the SonarQube server from its runner |
| GitHub Actions token permission | `contents: write` for image update | Allows the tag-update reusable workflow to push its Git commit |
| Self-hosted runner | Labels `self-hosted`, `linux`, `x64` | Must have Minikube, kubectl, and a `minikube` kubeconfig context for deployment |

The Docker Hub repositories must exist and be public, or Kubernetes must be
configured with image-pull credentials. GitHub-hosted runners cannot reach a
private/local Minikube cluster; the deployment workflow deliberately runs on
the self-hosted runner and aborts if its context is not `minikube`.

### Backend files (6)

| File | Why it exists |
|---|---|
| `backend/main.go` | Gin API, PostgreSQL connection/retry, project/task routes, SQL helpers, health endpoint, Prometheus metrics middleware and `/metrics`. |
| `backend/main_test.go` | Tests environment defaults and verifies request counters/labels from the Prometheus middleware without a database. |
| `backend/go.mod` | Go module name/version and direct/indirect library versions. |
| `backend/go.sum` | Integrity checksums for the exact Go dependency module contents. |
| `backend/Dockerfile` | Multi-stage Go build; produces a static binary and runs it as non-root in Distroless. |
| `backend/.dockerignore` | Keeps Git metadata, macOS metadata, and Markdown files out of the backend Docker build context. |

#### Backend endpoints

| Method | Route | Behavior |
|---|---|---|
| `GET` | `/health` | Returns a small JSON health response. |
| `GET` | `/metrics` | Exposes Prometheus-format request counters and duration histograms. |
| `GET` / `POST` | `/projects` | Lists projects or creates a project. |
| `GET` / `POST` | `/tasks` | Lists tasks for required `project_id` or creates a task. |
| `PATCH` | `/tasks/:id` | Updates only whitelisted task fields. |
| `GET` | `/search?q=...&project_id=...` | Case-insensitive task-title search within a project. |

The backend uses PostgreSQL placeholders for values and a whitelist for PATCH
column names. It has no authentication or authorization. The environment
variable `POSTGRES_URL` sets the database DSN; `PORT` sets the listening port.

### Frontend files (38)

| File | Why it exists |
|---|---|
| `frontend/package.json` | Scripts (`dev`, `build`, `preview`, `lint`, `test`) and React/Vite/UI/test dependencies. |
| `frontend/package-lock.json` | Exact npm dependency resolution for repeatable `npm ci` installs. |
| `frontend/Dockerfile` | Builds the React app with Node 24, then serves `dist` with Vite preview on port 4173. |
| `frontend/.dockerignore` | Excludes node_modules, build output, Git metadata, and OS metadata from image builds. |
| `frontend/index.html` | Vite HTML entry point, app mount element, title, favicon, fonts, and description. |
| `frontend/eslint.config.js` | ESLint flat configuration for JS/JSX, React hooks, and test globals. |
| `frontend/postcss.config.js` | Runs Tailwind CSS and Autoprefixer during stylesheet processing. |
| `frontend/tailwind.config.js` | Defines content scanning, dark-mode class strategy, colors, fonts, radii, and focus shadow. |
| `frontend/vite.config.js` | React plugin, development server, local API proxy, preview proxy, and Vitest settings. |
| `frontend/vite.preview.config.js` | Proxy configuration specifically used by the built Docker frontend to reach the Compose `backend` service. |
| `frontend/public/favicon.svg` | Browser tab icon using the NewdawnBoard four-square mark. |
| `frontend/src/main.jsx` | Browser entry: creates React root, router, React Query client, and imports global CSS. |
| `frontend/src/App.jsx` | Route table for dashboard, project page, and unknown-route redirect. |
| `frontend/src/api/client.js` | Small `fetch` wrapper that JSON-encodes requests and raises errors for non-2xx responses. |
| `frontend/src/hooks/useTasks.js` | React Query hooks for projects/tasks, create/update mutations, and cache invalidation. |
| `frontend/src/pages/DashboardPage.jsx` | Project overview, completion progress, status counts, project list, and recent tasks. |
| `frontend/src/pages/ProjectPage.jsx` | Project task view, board/list switch, status filtering, and task-create modal. |
| `frontend/src/components/layout/AppShell.jsx` | Shared page frame with sidebar, topbar, and routed content outlet. |
| `frontend/src/components/layout/CommandBar.jsx` | Debounced global search, keyboard shortcuts, result navigation, and result dropdown. |
| `frontend/src/components/layout/ProfileMenu.jsx` | Demo profile dropdown; user identity and menu actions are static because auth is absent. |
| `frontend/src/components/layout/Sidebar.jsx` | Dashboard/task navigation, project links, placeholder features, and sync/version display. |
| `frontend/src/components/layout/ThemeToggle.jsx` | Light/dark mode toggle persisted in browser localStorage. |
| `frontend/src/components/layout/Topbar.jsx` | Breadcrumbs, command bar, notifications placeholder, theme control, and profile control. |
| `frontend/src/components/tasks/KanbanBoard.jsx` | Groups tasks into status columns and supports drag/drop status updates with optimistic UI. |
| `frontend/src/components/tasks/KanbanBoard.test.jsx` | Tests column grouping/counts, drag/drop PATCH behavior, no-op drops, and optimistic cache update. |
| `frontend/src/components/tasks/TaskCard.jsx` | Reusable task summary card with status, priority, due date, assignee, and drag affordance. |
| `frontend/src/components/tasks/TaskCard.test.jsx` | Tests task rendering, optional avatar, and missing due-date behavior. |
| `frontend/src/components/tasks/TaskCreateModal.jsx` | Form modal for creating tasks through the API. |
| `frontend/src/components/tasks/TaskList.jsx` | Simple list layout for task cards and empty-state messaging. |
| `frontend/src/components/ui/Avatar.jsx` | Deterministic initials avatar with a color selected from a palette. |
| `frontend/src/components/ui/Badge.jsx` | Status and priority badge styles/labels with fallback styles. |
| `frontend/src/components/ui/Badge.test.jsx` | Tests known status/priority labels and unknown-status fallback. |
| `frontend/src/components/ui/Button.jsx` | Shared button with primary/secondary/ghost/danger variants and disabled state. |
| `frontend/src/components/ui/Button.test.jsx` | Tests button content, variants, click handling, and disabled styling. |
| `frontend/src/components/ui/Input.jsx` | Shared labeled input with error display and matching `label`/`input` IDs. |
| `frontend/src/components/ui/Logo.jsx` | SVG brand mark and wordmark with compact/icon-only variants. |
| `frontend/src/styles/index.css` | Tailwind layers plus design tokens, cards/buttons/inputs, dark mode, animations, and scrollbar styling. |
| `frontend/src/test/setup.js` | Registers Testing Library DOM matchers with Vitest. |

### Helm and Kubernetes deployment files (13)

| File | Why it exists |
|---|---|
| `deploy/helm/newdawnboard/Chart.yaml` | Helm chart identity, version, and application version. |
| `deploy/helm/newdawnboard/values.yaml` | Image repositories/tags, replicas, service ports, PostgreSQL settings, Secret references, storage size, and resource limits. |
| `deploy/helm/newdawnboard/templates/frontend-deployment.yaml` | Frontend Deployment with container port, image, readiness/liveness probes, and resources. |
| `deploy/helm/newdawnboard/templates/frontend-service.yaml` | Frontend Service; NodePort 30080 by default, configurable in values. |
| `deploy/helm/newdawnboard/templates/backend-deployment.yaml` | Backend Deployment, Secret-based DB password, DSN, health probes, and non-root security context. |
| `deploy/helm/newdawnboard/templates/backend-service.yaml` | ClusterIP backend Service on port 8080 selected by backend pod labels. |
| `deploy/helm/newdawnboard/templates/postgres-statefulset.yaml` | Single PostgreSQL replica, Secret-based password, health probes, init ConfigMap mount, and volume claim template. |
| `deploy/helm/newdawnboard/templates/postgres-service.yaml` | Internal PostgreSQL Service on port 5432. |
| `deploy/helm/newdawnboard/templates/postgres-init-configmap.yaml` | Packages the schema and seed SQL into a ConfigMap mounted by PostgreSQL. |
| `deploy/helm/newdawnboard/files/postgres-init/01_schema.sql` | Creates projects/tasks tables, constraints, indexes, and updated-at trigger. |
| `deploy/helm/newdawnboard/files/postgres-init/02_seed.sql` | Seeds two demo projects and ten tasks for first database initialization. |
| `deploy/kubernetes/apps/newdawnboard.yaml` | Argo CD child Application for the `newdawnboard` Helm chart and app namespace. |
| `deploy/kubernetes/bootstrap/root-app.yaml` | Argo CD root app-of-apps; recursively discovers Applications under `deploy/kubernetes/apps/`. |

### Important file relationships

- The API JSON fields and SQL columns are kept aligned by `Task`/`Project`
  structs in `backend/main.go` and the schema SQL.
- Helm templates read settings from `values.yaml`; Actions changes only image
  tags after a successful image build.
- The root Argo Application discovers `newdawnboard.yaml`. The child
  Application installs the chart into namespace `newdawnboard`.
- `postgres-init-configmap.yaml` embeds the SQL files; the PostgreSQL image
  runs them only on initial data-directory creation.
- Docker Compose uses those same SQL files through a read-only bind mount.

## 6. How to start locally with Docker Compose

From the repository root in PowerShell:

```powershell
Copy-Item .env.example .env
docker compose up --build
```

Open `http://localhost:8080`. The default Compose addresses are:

| Address | Purpose |
|---|---|
| `http://localhost:8080` | React frontend |
| `http://localhost:8081/health` | Go API health endpoint |
| `http://localhost:8081/metrics` | Go API Prometheus metrics endpoint |
| `localhost:5432` | PostgreSQL, exposed for local debugging |

Useful requests:

```powershell
curl http://localhost:8081/health
curl "http://localhost:8080/api/projects"
curl "http://localhost:8080/api/tasks?project_id=1"
```

Stop containers without deleting the database volume:

```powershell
docker compose down
```

**Destructive local reset:** `make reset` runs `docker compose down -v`, which
removes the named PostgreSQL volume and its data before recreating the stack.
The SQL seed data is loaded again on the next first initialization.

Useful Make targets: `make help`, `make setup`, `make up`, `make down`,
`make logs`, `make ps`, `make smoke`, and `make reset`.

## 7. Start/access the Minikube deployment

The active deployment is in a Minikube profile reachable from Ubuntu on WSL.
The Windows kubeconfig may point to a different cluster; always verify the
context inside the environment where Minikube is running.

### Check the existing cluster

In Ubuntu WSL:

```bash
export PATH="$HOME/.local/bin:$PATH"
kubectl config current-context
minikube status --profile minikube
kubectl get applications -n argocd
kubectl get pods,services,pvc -n newdawnboard
```

The expected context is `minikube`. The current deployment already has Argo CD
and its root/application objects; do not reinstall Argo CD unless rebuilding
the cluster.

### Bootstrap a fresh Minikube cluster

The README's recommended example is:

```powershell
minikube start --cpus=4 --memory=8192
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl rollout status deployment/argocd-server -n argocd --timeout=180s
```

Create the PostgreSQL password Secret locally; never commit the password:

```powershell
kubectl create namespace newdawnboard
$pgPassword = Read-Host "PostgreSQL password"
kubectl create secret generic newdawnboard-secrets `
  --namespace newdawnboard `
  --from-literal="postgres-password=$pgPassword" `
  --dry-run=client -o yaml | kubectl apply -f -
Remove-Variable pgPassword
```

Apply the root Application:

```powershell
kubectl apply -n argocd -f deploy/kubernetes/bootstrap/root-app.yaml
kubectl get applications -n argocd
kubectl get pods,services,pvc -n newdawnboard
```

Argo CD then discovers the child Application and synchronizes the Helm release.
No Helm install is required on the machine for Argo CD to render the chart;
Helm is optional for local `helm lint`/`helm template` checks.

### Open the application

Run this in the Ubuntu WSL terminal where Minikube is available:

```bash
minikube service frontend -n newdawnboard --url
```

Open the printed URL in a Windows browser. Keep that terminal open: with the
Linux Docker driver, Minikube keeps a temporary proxy alive from the command.
The returned port is dynamic and should not be hard-coded. The Service's
cluster NodePort is `30080`, but direct access from Windows may not work when
Minikube runs inside WSL.

### Argo CD web UI

In another terminal:

```bash
kubectl port-forward svc/argocd-server -n argocd 8080:443
```

Retrieve the initial admin password (only for a fresh Argo CD installation):

```bash
password=$(kubectl get secret argocd-initial-admin-secret -n argocd \
  -o jsonpath='{.data.password}' | base64 -d)
printf '%s\n' "$password"
```

Open `https://localhost:8080`, sign in as `admin`, and change the initial
password.

## 8. How GitOps keeps deployment current

1. Git is the desired-state source: Argo CD follows `main` and the
   `deploy/kubernetes/apps` path.
2. The root Application discovers the NewdawnBoard child Application.
3. The child Application points at `deploy/helm/newdawnboard` and renders the
   chart into `newdawnboard`.
4. The automated sync policy applies new manifests and self-heals drift.
5. A changed image tag in `values.yaml` changes the desired frontend/backend
   Deployment images; Kubernetes rolls out new pods.
6. PostgreSQL data stays on its PVC across normal pod restarts.

GitHub Actions has no cluster credentials. The self-hosted runner has local
Minikube access and applies the root Application; Argo CD performs the ongoing
Git-to-Kubernetes reconciliation.

## 9. Security, persistence, and limitations

- `.env.example` contains safe demo credentials. Use strong local passwords
  outside a throwaway demo and keep `.env` untracked.
- Kubernetes PostgreSQL credentials are supplied through the
  `newdawnboard-secrets` Secret. The chart references the Secret; it does not
  put the password into Helm values.
- PostgreSQL has a 2 GiB PVC. Keep backups before any PVC deletion or cluster
  reset.
- No application login, authorization, user records, or per-project access
  controls exist. Do not expose this demo publicly with real data.
- The API `/metrics` endpoint still exists, but Prometheus/Grafana are not
  installed in the current cluster. There is no live metrics dashboard.
- The backend uses `sslmode=disable` for this local demo; do not copy this
  database configuration into a production environment.
- PostgreSQL init scripts are not migrations. Schema changes need a real
  migration strategy once data must be preserved.
- `frontend/src/components/layout/ProfileMenu.jsx` and notifications are
  demo/stub UI, not working authentication or notification services.

## 10. Troubleshooting

| Symptom | First checks |
|---|---|
| GitHub deployment job remains queued | Confirm the self-hosted `linux`/`x64` runner is online and has the repository configured. |
| Job refuses to deploy | Run `kubectl config current-context` on the runner; it must be `minikube`. |
| Argo app is OutOfSync/Progressing | `kubectl get applications -n argocd`; inspect the Argo Application events and pod readiness. |
| `ImagePullBackOff` | Confirm Docker Hub repositories/tags exist and are public, or configure image-pull credentials. |
| Backend is not Ready | `kubectl logs -n newdawnboard deploy/backend`; check the PostgreSQL Secret and DB service. |
| Frontend can't reach API | Check the frontend proxy configuration and `backend` Service/port 8080. |
| Seed/demo content did not change | Existing PVCs are not reinitialized; use a migration or deliberately reset data. |
| `minikube service --url` address stops responding | The tunnel process/terminal was closed; rerun the command and use its new URL. |
| Metrics dashboard missing | Expected: Prometheus/Grafana were removed; only the backend metrics endpoint remains. |

## 11. Verification and current operation

- Current cluster check showed Argo Applications Synced/Healthy, frontend and
  backend Ready, PostgreSQL Running, and the PostgreSQL PVC Bound.
- The backend test command is `go test ./...`. Frontend checks are
  `npm run lint` and `npm run test`; from PowerShell use `npm.cmd` if the
  execution policy blocks `npm.ps1`.
- The GitHub Actions pipeline runs the configured checks automatically on
  pushes to `main`.

## 12. Quick command reference

```bash
# Local compose (run from repository root)
docker compose up --build
docker compose down

# Kubernetes status (run in Minikube's WSL environment)
kubectl config current-context
kubectl get applications -n argocd
kubectl get pods,services,pvc -n newdawnboard

# Browser access (keep command running)
minikube service frontend -n newdawnboard --url
```

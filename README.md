<<<<<<< HEAD
# NewDawn Board - End-to-End DevSecOps Project

NewDawn Board is a full-stack project and task management application secured and automated with GitHub Actions. It uses React for the frontend, Go for the REST API, and PostgreSQL for persistent storage. The complete CI/CD pipeline performs code quality, secret, dependency, container, SAST, test, build, deployment, and DAST checks.

## Architecture

```mermaid
flowchart LR
    Developer["Developer"] -->|"Push / Pull Request"| GitHub["GitHub Repository"]
    GitHub -->|"Push to main"| Orchestrator["devsecops-ci.yml"]

    subgraph CI["Continuous Integration"]
        direction TB
        Quality["ESLint / Go fmt / Go vet"]
        Secrets["Gitleaks Secret Scan"]
        Dependencies["npm audit / govulncheck"]
        DockerLint["Hadolint"]
        ContainerScan["Trivy Image Scan"]
        SAST["SonarQube SAST"]
        Tests["Vitest / Go Tests"]

        Quality --> Gates
        Secrets --> Gates
        Dependencies --> Gates
        DockerLint --> ContainerScan
        ContainerScan --> Gates
        SAST --> Gates
        Tests --> Gates
        Gates["Security and quality gates passed"]
    end

    Orchestrator --> Quality
    Orchestrator --> Secrets
    Orchestrator --> Dependencies
    Orchestrator --> DockerLint
    Orchestrator --> SAST
    Orchestrator --> Tests

    Gates --> Build["Build frontend + backend images"]
    Build --> Hub["Docker Hub"]

    subgraph CD["Continuous Deployment"]
        direction TB
        Runner["Self-hosted Linux Runner"]
        Compose["Docker Compose"]
        Frontend["React / Vite Frontend"]
        Backend["Go REST API"]
        Postgres["PostgreSQL"]

        Runner -->|"Pull tagged images"| Hub
        Runner --> Compose
        Compose --> Frontend
        Compose --> Backend
        Compose --> Postgres
        Backend --> Postgres
        Frontend -->|"/api/*"| Backend
    end

    Hub --> Runner
    Compose --> DAST["OWASP ZAP DAST"]
    User["End User"] -->|"http://host:8080"| Frontend
```

### Runtime architecture

```mermaid
flowchart LR
    Browser["Browser"] -->|"Host port 8080"| Frontend["Frontend container<br/>Node + Vite preview"]
    Frontend -->|"Rewrite /api to /"| Backend["Backend container<br/>Go + Gin"]
    Backend -->|"POSTGRES_URL"| Postgres["Postgres container<br/>PostgreSQL 16"]
    Backend -.->|"Host port 8081"| Operator["Developer / curl"]
    Postgres -.->|"Host port 5432"| Operator

    subgraph DockerNetwork["Docker Compose network"]
        Frontend
        Backend
        Postgres
    end
```

## Technology Stack

| Area | Technology |
|---|---|
| Frontend | React 18, Vite 8, React Router, TanStack Query, Tailwind CSS |
| Backend | Go 1.x, Gin, database/sql, lib/pq |
| Database | PostgreSQL 16 Alpine |
| Containers | Docker, Docker Compose, multi-stage Dockerfiles |
| CI/CD | GitHub Actions, reusable workflows |
| Code quality | ESLint, Go fmt, Go vet |
| SAST | SonarQube |
| Secret scanning | Gitleaks |
| Dependency scanning | npm audit, govulncheck |
| Container security | Hadolint, Trivy |
| DAST | OWASP ZAP baseline scan |
| Registry | Docker Hub |
| Deployment | Self-hosted Linux GitHub Actions runner |

## Repository Layout

```text
.
├── .github/workflows/
│   ├── devsecops-ci.yml       Main CI/CD orchestrator
│   ├── code-quality.yml       ESLint, Go fmt, Go vet
│   ├── secret-scanning.yml    Gitleaks
│   ├── dependency-scanning.yml npm audit, govulncheck
│   ├── docker-scanning.yml    Hadolint and Trivy
│   ├── sonar-scanning.yml     SonarQube SAST
│   ├── code-test.yml          Vitest and Go tests
│   ├── docker-build-push.yml  Build and push Docker images
│   ├── deploy.yml             Pull and deploy with Docker Compose
│   └── dast.yml               OWASP ZAP baseline scan
├── backend/
│   ├── main.go                Gin API and PostgreSQL logic
│   ├── main_test.go           Go tests
│   ├── Dockerfile             Multi-stage distroless image
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/                   React source
│   ├── Dockerfile             Multi-stage Vite image
│   ├── package.json
│   └── vite.preview.config.js Proxy configuration
├── init/postgres/
│   ├── 01_schema.sql          Database schema
│   └── 02_seed.sql            Demo data
├── docker-compose.yml         Complete application stack
├── .env.example               Environment variable template
├── Makefile                   Developer convenience commands
└── sonar-project.properties   SonarQube project settings
```

## Prerequisites

### Local development

- Docker Desktop with Docker Compose
- Git
- Optional: Make
- Optional for native development: Node.js 20+ and Go 1.23+

### GitHub Actions

- A GitHub repository
- A Docker Hub account
- A SonarQube server
- A Linux self-hosted runner registered on the repository
- Docker and Docker Compose installed on the self-hosted runner

## 1. Local Application Setup

Run all commands from the repository root.

### Windows PowerShell

```powershell
git clone https://github.com/narendra1416/newdawn-board.git
cd newdawn-board
Copy-Item .env.example .env
docker compose up --build
```

### Linux or macOS

```bash
git clone https://github.com/narendra1416/newdawn-board.git
cd newdawn-board
cp .env.example .env
docker compose up --build
```

Open the application:

- Frontend: `http://localhost:8080`
- Backend health: `http://localhost:8081/health`
- PostgreSQL: `localhost:5432`

Stop and remove containers:

```bash
docker compose down
```

Remove containers and database data:

```bash
docker compose down -v
```

### Make commands

```bash
make help
make setup
make up
make ps
make logs
make smoke
make reset
make down
```

## 2. Environment Configuration

The committed [.env.example](.env.example) is the configuration template.

| Variable | Default | Purpose |
|---|---:|---|
| `POSTGRES_USER` | `devboard` | PostgreSQL username |
| `POSTGRES_PASSWORD` | `devboard` | PostgreSQL password |
| `POSTGRES_DB` | `devboard` | PostgreSQL database name |
| `BACKEND_PORT` | `8080` | Backend listening port inside the container |
| `POSTGRES_HOST_PORT` | `5432` | PostgreSQL host port |
| `BACKEND_HOST_PORT` | `8081` | Backend host port |
| `FRONTEND_HOST_PORT` | `8080` | Frontend host port |

The real `.env` file is ignored by Git. Docker Compose validates the configuration and injects these values into the containers.

## 3. Container Build and Manual Verification

Build the application images:

```bash
docker build -t devboard-frontend ./frontend
docker build -t devboard-backend ./backend
```

Verify the deployed stack:

```bash
curl http://localhost:8081/health
curl "http://localhost:8080/api/tasks?project_id=1"
curl "http://localhost:8080/api/projects"
```

## 4. GitHub Repository Secrets and Variables

Open **Repository Settings > Secrets and variables > Actions**.

### Repository variables

| Variable | Example |
|---|---|
| `DOCKERHUB_USERNAME` | `narendra1416` |

### Repository secrets

| Secret | Purpose |
|---|---|
| `DOCKERHUB_TOKEN` | Push and pull Docker Hub images |
| `SONAR_TOKEN` | Authenticate with SonarQube |
| `SONAR_HOST_URL` | SonarQube server URL |

GitHub also provides `GITHUB_TOKEN` automatically for Gitleaks and ZAP operations.

Store the Docker Hub password or access token, not the account password, when creating `DOCKERHUB_TOKEN`.

## 5. Configure the Self-Hosted Runner

On the Linux deployment host:

1. Open **Repository Settings > Actions > Runners**.
2. Add a new Linux self-hosted runner.
3. Follow the supplied registration commands.
4. Install Docker and Docker Compose.
5. Start the runner as a service.
6. Add these labels to the runner or use the exact required labels:

```text
self-hosted
linux
x64
```

Confirm Docker access:

```bash
docker version
docker compose version
docker info
```

The SonarQube and deployment workflows run only on runners matching `[self-hosted, linux, x64]`.

## 6. Configure SonarQube

The Sonar project is defined in [sonar-project.properties](sonar-project.properties):

```properties
sonar.projectKey=newdawn-board
sonar.projectName=newdawn-board
sonar.sources=backend,frontend
```

In SonarQube:

1. Create or identify a project using key `newdawn-board`.
2. Generate an analysis token.
3. Add the token as `SONAR_TOKEN`.
4. Add the server URL, for example `http://192.168.1.10:9000`, as `SONAR_HOST_URL`.
5. Ensure the SonarQube server is reachable from the self-hosted runner.

## 7. CI/CD Pipeline

The pipeline is triggered automatically by every push to the `main` branch.

### Main orchestrator

[.github/workflows/devsecops-ci.yml](.github/workflows/devsecops-ci.yml) calls the reusable workflows and controls stage dependencies.

### CI stages

| Stage | Tools | Implementation |
|---|---|---|
| Code quality | ESLint, Go fmt, Go vet | Lints frontend code and verifies Go formatting and static issues |
| Secret scan | Gitleaks | Searches Git history and source for exposed secrets |
| Dependency scan | npm audit, govulncheck | Audits Node and Go dependencies |
| Docker scan | Hadolint, Trivy | Lints Dockerfiles and scans both application images for critical vulnerabilities |
| SAST | SonarQube | Analyzes backend and frontend source code |
| Tests | Vitest, Go test | Executes frontend and backend test suites |
| Build and push | Docker Build Push | Builds and publishes frontend and backend images to Docker Hub |

The Docker build and push stage waits for code quality, secret scanning, dependency scanning, Docker scanning, tests, and SonarQube scanning.

### CD stages

1. The deployment workflow logs in to Docker Hub.
2. It validates Docker and Docker Compose.
3. It creates `.env` from `.env.example`.
4. It validates `docker-compose.yml`.
5. It pulls the latest frontend and backend images.
6. It starts or updates PostgreSQL, backend, and frontend.
7. It displays Compose service status.
8. The DAST workflow waits for port 8080 and runs an OWASP ZAP baseline scan.

## 8. Trigger the Pipeline

```bash
git add .
git commit -m "Enable end-to-end DevSecOps pipeline"
git push origin main
```

Open **GitHub Repository > Actions** to monitor the run. The `devsecops-ci` workflow is the entry point.

## 9. API Endpoints

The frontend calls these through `/api/*`. The proxy removes `/api` and forwards the request to the Go backend.

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Backend health check |
| `GET` | `/projects` | List projects |
| `POST` | `/projects` | Create a project |
| `GET` | `/tasks?project_id=N` | List tasks for a project |
| `POST` | `/tasks` | Create a task |
| `PATCH` | `/tasks/:id` | Update a task |
| `GET` | `/search?q=term&project_id=N` | Search tasks |

## 10. Security Controls

- Gitleaks checks repository history for credentials and secrets.
- npm audit checks JavaScript dependencies.
- govulncheck checks Go dependencies for known vulnerabilities.
- Hadolint validates frontend and backend Dockerfiles.
- Trivy scans both built images and fails on `CRITICAL` vulnerabilities that are not marked unfixed.
- SonarQube provides SAST, bugs, code smells, and maintainability findings.
- GitHub Actions uses reusable workflows and explicit stage dependencies.
- Backend and frontend deployment images are built only after all configured CI gates complete.
- OWASP ZAP performs an automated baseline DAST scan against the running frontend.
- The backend Docker image is non-root and uses the distroless runtime image.
- PostgreSQL credentials are supplied through environment variables and are not embedded in application code.

## 11. Troubleshooting

### Frontend cannot reach the backend

Confirm the frontend proxy in [frontend/vite.preview.config.js](frontend/vite.preview.config.js) targets `http://backend:8080`. The frontend, backend, and PostgreSQL containers must share the Compose network.

### Backend cannot connect to PostgreSQL

Run:

```bash
docker compose ps
docker compose logs postgres
docker compose logs backend
```

The Compose health check requires PostgreSQL to be healthy before the backend starts.

### Port 8080 is already in use

Change `FRONTEND_HOST_PORT` in `.env`, then restart:

```bash
docker compose down
docker compose up --build
```

### Pipeline cannot find the self-hosted runner

- Verify the runner is online in **Repository Settings > Actions > Runners**.
- Verify it has `self-hosted`, `linux`, and `x64` labels.
- Verify Docker and Docker Compose can run as the runner service user.

### Docker Hub login fails

- Verify `DOCKERHUB_USERNAME`.
- Verify `DOCKERHUB_TOKEN` contains a valid Docker Hub access token.
- Use the same username in the repository variable and Docker Hub account.

### SonarQube scan fails

- Verify `SONAR_TOKEN` and `SONAR_HOST_URL`.
- Confirm `sonar-project.properties` uses the correct project key.
- Ensure the runner can reach the SonarQube server.

### DAST scan reports the application is not ready

The ZAP job expects the application at `http://localhost:8080`. Confirm the deployment workflow completed successfully and that port `8080` is available on the runner.

## Cleanup

Stop the local stack:

```bash
docker compose down
```

Delete the local database volume:

```bash
docker compose down -v
```

Remove the locally built images:

```bash
docker rmi devboard-frontend devboard-backend
```
=======
# NewdawnBoard — UI + Go + Postgres

This is the NewdawnBoard UI, with data coming
from a **real backend** instead of fake in-memory data.

Three pieces talk to each other:

```
browser  →  frontend (React)  →  backend (Go API)  →  database (Postgres)
```

- **frontend** — the React app. It also forwards anything starting with `/api`
  to the backend.
- **backend** — a small Go program that reads and writes the database.
- **database** — Postgres, with some example projects and tasks loaded on first
  start.

There's no login and no AI here on purpose. The whole point is to *see how the
pieces connect*.

---

## What you need

- **Docker** (with Docker Compose, which comes with Docker Desktop).
- That's it. You do **not** need Node, Go, or Postgres installed — they all run
  inside containers.

---

## Part 1 — The manual way (do it by hand to understand it)

Run all commands from this folder. We'll start the three pieces one by one, the
hard way, so you can see exactly what Docker Compose does for you later.

### Step 1: Create a network

Containers can only find each other by name if they're on the **same network**.
So first we make one:

```bash
docker network create newdawnboard-net
```

### Step 2: Build the images

The frontend and backend are *our* code, so we build an image for each. The
database is not our code — it's the official Postgres image — so there's
nothing to build for it.

```bash
docker build -t newdawnboard-frontend ./frontend
docker build -t newdawnboard-backend ./backend
```

The first build downloads base images and compiles the code, so it can take a
few minutes. Later builds are much faster.

### Step 3: Run the database

We name it `postgres`. The backend will look for it by that exact name. The
`-v ./deploy/helm/newdawnboard/files/postgres-init:...` line loads the example
data the first time it starts.

```bash
docker run -d --name postgres --network newdawnboard-net \
  -e POSTGRES_USER=newdawnboard \
  -e POSTGRES_PASSWORD=newdawnboard \
  -e POSTGRES_DB=newdawnboard \
  -v "$PWD/deploy/helm/newdawnboard/files/postgres-init":/docker-entrypoint-initdb.d:ro \
  -p 5432:5432 \
  postgres:16-alpine
```

### Step 4: Run the backend

We name it `backend` (the frontend looks for this name). We also tell it how to
reach the database with `POSTGRES_URL` — notice it uses the name `postgres`.

```bash
docker run -d --name backend --network newdawnboard-net \
  -e PORT=8080 \
  -e POSTGRES_URL="postgres://newdawnboard:newdawnboard@postgres:5432/newdawnboard?sslmode=disable" \
  -p 8081:8080 \
  newdawnboard-backend
```

### Step 5: Run the frontend

It serves the app on port 4173 inside the container; we map it to 8080 on your
machine.

```bash
docker run -d --name frontend --network newdawnboard-net \
  -p 8080:4173 \
  newdawnboard-frontend
```

### Step 6: Open it and check

Open **http://localhost:8080** in your browser — you should see the NewdawnBoard
dashboard with some example tasks. (If the page shows an error for a second on
first load, the backend is still starting up — just refresh.)

Then check the wiring from the terminal:

```bash
curl http://localhost:8081/health                      # backend says OK
curl "http://localhost:8080/api/tasks?project_id=1"    # app → backend → database
```

### Step 7: Stop and clean up

```bash
docker rm -f frontend backend postgres
docker network rm newdawnboard-net
```

### The one thing to remember: names

The backend finds the database using the name `postgres` (see `POSTGRES_URL`).
The frontend finds the backend using the name `backend` (see
`frontend/vite.config.js`). So those container **names must match**, and they
only work because everything is on the same `newdawnboard-net` network.

That's a lot of typing, and you have to start them in the right order. This is
exactly the problem Docker Compose solves.

---

## Part 2 — The easy way: Docker Compose

Compose does everything from Part 1 — the network, the names, the order, the
environment values — from one file (`docker-compose.yml`).

First, create your settings file (one time only). Compose reads it to fill in
passwords and ports, so the stack won't start without it:

```bash
cp .env.example .env
```

Then start everything with one command:

```bash
docker compose up --build
```

The first build can take a few minutes. When it's done, open
**http://localhost:8080** in your browser.

Stop it:

```bash
docker compose down
```

| Piece    | Open in browser / curl        | Notes                                   |
| -------- | ----------------------------- | --------------------------------------- |
| Frontend | http://localhost:8080         | the app; forwards `/api` to the backend |
| Backend  | http://localhost:8081/health  | the Go API (the app uses it via `/api`) |
| Postgres | localhost:5432                | user / password: `newdawnboard` / `newdawnboard`|

---

## Part 3 — The shortcut: `make`

You don't even have to remember the Compose commands. Run `make` to see what's
available:

```bash
make           # list all commands
make setup     # create your .env file (first time only)
make up        # build and start everything
make down      # stop everything
make logs      # watch the logs
make reset     # wipe the database and start fresh
make smoke     # quick check that everything works
```

`make up` creates `.env` for you automatically, so it's the simplest way to start.

> `make` is optional. It's already available on Linux and macOS (on macOS you may
> need Xcode Command Line Tools: `xcode-select --install`). On Windows, either use
> WSL or just run the `docker compose` commands from Part 2 directly.

---

## Part 4 — Minikube with Argo CD and monitoring

The Kubernetes setup lives in `deploy/helm/newdawnboard/`. Argo CD reconciles the
frontend, Go API, PostgreSQL, and a Prometheus/Grafana stack from this Git
repository. The existing GitHub Actions pipeline publishes both `latest` and
commit-SHA image tags; after publishing, it commits the new SHA tags to the
Helm chart's `values.yaml`. Argo CD then deploys that revision.

The PostgreSQL password is deliberately not stored in Git. From PowerShell,
start Minikube, install Argo CD, and create the local-only database Secret:

Before syncing, rename the GitHub repository to `NewdawnBoard`. The Argo CD
Applications point to `https://github.com/narendra1416/NewdawnBoard.git`.
After renaming, update your local Git remote if needed.

```powershell
minikube start --cpus=4 --memory=8192
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl rollout status deployment/argocd-server -n argocd --timeout=180s

kubectl create namespace newdawnboard
$pgPassword = Read-Host "PostgreSQL password"
kubectl create secret generic newdawnboard-secrets `
  --namespace newdawnboard `
  --from-literal="postgres-password=$pgPassword"
Remove-Variable pgPassword

kubectl apply -n argocd -f deploy/kubernetes/bootstrap/root-app.yaml
```

Create the Docker Hub repositories `narendra1416/newdawnboard-frontend` and
`narendra1416/newdawnboard-backend`. They must be public for the cluster to pull
images without additional credentials. For private repositories, create an
image-pull Secret in `newdawnboard` and reference it from the application pod
specs.
Configure the GitHub repository variable `DOCKERHUB_USERNAME` and secret
`DOCKERHUB_TOKEN`; allow GitHub Actions to write repository contents so the
pipeline can commit image-tag updates.

Check Argo CD and workloads:

```powershell
kubectl get applications -n argocd
kubectl get pods,services -n newdawnboard
minikube service frontend -n newdawnboard --url
```

Open the URL printed by Minikube for the board. The PostgreSQL Service is
cluster-internal; its data persists in a PVC. The schema and demo seed SQL run
only when PostgreSQL initializes an empty volume.

To open the Argo CD UI in another terminal, port-forward the service and read
its initial admin password:

```powershell
kubectl port-forward svc/argocd-server -n argocd 8080:443
kubectl get secret argocd-initial-admin-secret -n argocd `
  -o jsonpath="{.data.password}"
```

Decode the password from Base64 before signing in as `admin` at
`https://localhost:8080`.

The monitoring chart scrapes Kubernetes and node metrics. The Go API also
exposes `/metrics`, and its `ServiceMonitor` adds request count and latency
metrics to Prometheus. Port-forward Grafana to open it at
`http://localhost:3000`:

```powershell
kubectl port-forward -n monitoring svc/kube-prometheus-stack-grafana 3000:80
```

Grafana's initial admin password is stored in the `kube-prometheus-stack-grafana`
Secret in the `monitoring` namespace. Retrieve it with:

```powershell
[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String(
  (kubectl get secret -n monitoring kube-prometheus-stack-grafana `
    -o jsonpath="{.data.admin-password}")
))
```

Do not edit image tags directly in the cluster: update Git instead, and let
Argo CD reconcile it. The pipeline uses `yq` to update the two image tags in
`deploy/helm/newdawnboard/values.yaml`.

---

## Settings live in `.env`

All the changeable values (passwords, ports) live in one file. The first time,
copy the example:

```bash
cp .env.example .env     # or: make setup
```

`.env.example` is the template kept in git. Your real `.env` is ignored by git,
so in a real project your secrets never get committed.

---

## The API (for reference)

The browser calls these as `/api/...`; the backend serves them at the root.

| Method | Path                      | What it does                          |
| ------ | ------------------------- | ------------------------------------- |
| GET    | `/projects`               | list projects                         |
| POST   | `/projects`               | create a project                      |
| GET    | `/tasks?project_id=N`     | list tasks in a project               |
| POST   | `/tasks`                  | create a task                         |
| PATCH  | `/tasks/:id`              | update a task (e.g. change status)    |
| GET    | `/search?q=&project_id=N` | search tasks by title                 |
| GET    | `/health`                 | health check                          |

## Folder layout

```
.
├── docker-compose.yml   starts frontend + backend + postgres together
├── Makefile             short commands (make up, make down, ...)
├── .env.example         template for settings (copy to .env)
├── frontend/            React app (Vite). Serves the UI, forwards /api
├── backend/             Go API (main.go + Dockerfile)
└── deploy/              Helm chart, schema + example data, GitOps apps
```
>>>>>>> 9947444 (Initial Commit)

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

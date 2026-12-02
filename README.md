# NewdawnBoard

NewdawnBoard is a small full-stack project and task tracker. Its delivery and
runtime architecture is:

```mermaid
flowchart LR
    developer["Developer"] -->|"push to main"| repository["GitHub repository<br/>source and Helm chart"]
    repository --> checks["GitHub Actions<br/>quality, security, and tests"]
    checks --> build["Build frontend and backend images"]
    build --> registry["Docker Hub"]
    build --> tags["Update Helm image tags"]
    tags -->|"commit tag update"| repository

    runner["Self-hosted Linux runner<br/>Minikube host"] -->|"push deploy or manual dispatch"| rootApp["Argo CD root Application"]
    repository -. Argo CD watches main .-> argocd

    browser["Browser"] --> frontend
    subgraph minikube["Minikube"]
        rootApp --> argocd["Argo CD"]
        argocd -->|"syncs Helm chart"| release["NewdawnBoard Helm release"]
        release --> frontend["React frontend"]
        release --> api["Go API"]
        release --> database["PostgreSQL<br/>persistent volume"]
        frontend --> api --> database
    end

    registry -->|"pull image"| frontend
    registry -->|"pull image"| api
```

The repository includes Docker Compose for local development and a Helm chart
managed by Argo CD for deployment to Minikube.

For the full architecture, file-by-file guide, startup instructions, and
GitHub Actions walkthrough, see the [project guide PDF](docs/NewdawnBoard-Project-Guide.pdf)
or its [editable Markdown source](docs/NewdawnBoard-Project-Guide.md).

## Requirements

- Docker with Docker Compose
- Git
- Minikube and `kubectl` for the Kubernetes setup
- A Docker Hub account for publishing the frontend and backend images
- A self-hosted Linux runner on the Minikube host for deployment and SonarQube
  scanning

Helm is optional for local chart validation; Argo CD renders the chart itself.

## Run locally with Docker Compose

From the repository root, create the local environment file and start the stack:

```powershell
Copy-Item .env.example .env
docker compose up --build
```

Open `http://localhost:8080`. To stop the stack:

```powershell
docker compose down
```

| Service | Address | Notes |
|---|---|---|
| Frontend | `http://localhost:8080` | Proxies `/api` requests to the backend |
| Backend health | `http://localhost:8081/health` | Go API health check |
| Backend metrics | `http://localhost:8081/metrics` | Prometheus metrics |
| PostgreSQL | `localhost:5432` | Local development database |

The demo credentials in `.env.example` are for local development only. The
PostgreSQL schema and demo data are loaded when the database volume is first
initialized. Existing volumes are not reinitialized when the SQL files change.

## GitHub Actions and GitOps image updates

On pushes to `main`, `.github/workflows/devsecops-ci.yml` runs the configured
quality, security, dependency, Docker, SonarQube, and test workflows. Once those
checks pass, GitHub Actions builds and pushes the frontend and backend images
with both a commit-SHA tag and `latest`. It then updates the image tags in
`deploy/helm/newdawnboard/values.yaml` and commits the change. The
`deploy-via-argocd` job applies the root Argo CD Application and waits for the
NewdawnBoard application to become healthy. It runs after successful image
updates on `main`, or can be started manually with `workflow_dispatch` without
rebuilding images.

Argo CD, running in Minikube, detects the Git change and deploys the Helm
release for NewdawnBoard.
The deployment job runs on a self-hosted Linux runner on the Minikube host; a
GitHub-hosted runner cannot reach a local Minikube cluster. The runner must have
`minikube`, `kubectl`, and a `minikube` kubeconfig context available. The job
checks the context before applying anything, so it fails rather than deploy to
another cluster. GitHub Actions needs no Kubernetes credentials in repository
secrets; Argo CD performs the continuous Helm sync from Git. The Compose-based
reusable deployment workflows have been removed from the active pipelines.

Configure these GitHub Actions settings:

| Type | Name | Value / purpose |
|---|---|---|
| Repository variable | `DOCKERHUB_USERNAME` | `narendra1416` |
| Repository secret | `DOCKERHUB_TOKEN` | Docker Hub access token that can push images |
| Repository secret | `SONAR_TOKEN` | SonarQube analysis token |
| Repository secret | `SONAR_HOST_URL` | URL of the SonarQube server |

Create these Docker Hub repositories under the configured account:

- `newdawnboard-frontend`
- `newdawnboard-backend`

Make them public so Minikube can pull them without credentials, or add
Kubernetes image-pull credentials if they are private. The image-update job
needs permission to write repository contents. Its GitOps commit uses
`[skip ci]` to avoid starting another build.

The SonarQube workflow runs on a self-hosted runner labeled `self-hosted`,
`linux`, and `x64`. Register it in **Repository Settings > Actions > Runners**
and keep it online when the workflow runs. The `SONAR_HOST_URL` is accessed
from that runner; if SonarQube is on the same host, `http://localhost:9000`
works. If the runner is inside WSL or a container, `localhost` refers to that
environment, so use the host address reachable from the runner instead.

## Deploy to Minikube with Argo CD

The application Helm chart is in `deploy/helm/newdawnboard/`. Argo CD
Applications in `deploy/kubernetes/` install that chart.

The Application manifests reference
`https://github.com/narendra1416/newdawn-board.git`. If you deploy from a
different repository, update the `repoURL` values in the Application manifests.
If the repository is private, configure Git credentials in Argo CD too.

Start Minikube and install Argo CD from PowerShell:

```powershell
minikube start --cpus=4 --memory=8192
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl rollout status deployment/argocd-server -n argocd --timeout=180s
```

Create the PostgreSQL Secret locally. Do not commit this password to Git:

```powershell
kubectl create namespace newdawnboard
$pgPassword = Read-Host "PostgreSQL password"
kubectl create secret generic newdawnboard-secrets `
  --namespace newdawnboard `
  --from-literal="postgres-password=$pgPassword" `
  --dry-run=client -o yaml | kubectl apply -f -
Remove-Variable pgPassword
```

Apply the root Application. It discovers the NewdawnBoard Application under
`deploy/kubernetes/apps/` and lets Argo CD synchronize it:

```powershell
kubectl apply -n argocd -f deploy/kubernetes/bootstrap/root-app.yaml
kubectl get applications -n argocd
kubectl get pods,services -n newdawnboard
```

Open the frontend using the Minikube service URL:

```powershell
minikube service frontend -n newdawnboard --url
```

The frontend is exposed through a NodePort. The backend and PostgreSQL remain
cluster-internal. PostgreSQL uses a persistent volume claim; its initialization
SQL runs only for a newly initialized database volume.

### Argo CD UI

In another PowerShell terminal, forward the Argo CD service:

```powershell
kubectl port-forward svc/argocd-server -n argocd 8080:443
```

Retrieve the initial admin password:

```powershell
$encodedPassword = kubectl get secret argocd-initial-admin-secret `
  -n argocd -o jsonpath="{.data.password}"
[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($encodedPassword))
```

Sign in as `admin` at `https://localhost:8080`. Change the initial password
after signing in.

## Optional local checks

Validate the Helm chart locally:

```powershell
helm lint deploy/helm/newdawnboard
helm template newdawnboard deploy/helm/newdawnboard --namespace newdawnboard
```

Run backend and frontend checks:

```powershell
Push-Location backend
go test ./...
go vet ./...
Pop-Location

Push-Location frontend
npm ci
npm run lint
npm run test
Pop-Location
```

## API endpoints

The frontend calls these endpoints through `/api/*`; its proxy removes the
`/api` prefix before forwarding to the Go API.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | Backend health check |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/projects` | List projects |
| `POST` | `/projects` | Create a project |
| `GET` | `/tasks?project_id=N` | List tasks for a project |
| `POST` | `/tasks` | Create a task |
| `PATCH` | `/tasks/:id` | Update a task |
| `GET` | `/search?q=term&project_id=N` | Search tasks |

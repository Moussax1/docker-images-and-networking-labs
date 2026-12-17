# docker-images-and-networking-labs

[![Docker](https://img.shields.io/badge/Docker-29.1.3-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)
[![Python](https://img.shields.io/badge/Python-3.12--slim-3776AB?logo=python&logoColor=white)](https://www.python.org/)
[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Redis](https://img.shields.io/badge/Redis-7--alpine-DC382D?logo=redis&logoColor=white)](https://redis.io/)

Academic repository containing the Dockerfiles, application code, Swarm stack configuration, and command outputs for the two Docker workshops in the Virtualization and Cloud course.

## Academic Context

| Field | Details |
|-------|---------|
| Course | Virtualisation et Cloud |
| Institution | Universite SESAME |
| Instructor | Jihene Khoualdi |
| Author | Yassine Ben Moussa |
| Academic Year | 2026 - 2027 |
| Docker Hub | [yassinebenmoussax/monapp](https://hub.docker.com/r/yassinebenmoussax/monapp) |

This repository is an individual academic deliverable prepared for grading and reference. Each directory corresponds to a workshop module, and every command below was executed inside an Ubuntu 25.04 virtual machine running Docker 29.1.3.

## Repository Structure

```text
docker-images-and-networking-labs/
├── README.md
├── .gitignore
├── screenshots/
│   ├── workshop1-app.png
│   ├── workshop1-ping.png
│   ├── workshop1-layers.png
│   ├── workshop1-go.png
│   ├── workshop1-registry.png
│   ├── workshop2-volume.png
│   ├── workshop2-bind-mount.png
│   ├── workshop2-redis.png
│   └── bonus-swarm.png
├── atelier1/
│   ├── app/
│   │   ├── app.py
│   │   ├── requirements.txt
│   │   ├── Dockerfile
│   │   └── .dockerignore
│   ├── ping/
│   │   └── Dockerfile
│   ├── couches/
│   │   ├── Dockerfile.trois
│   │   └── Dockerfile.un
│   └── go/
│       ├── main.go
│       ├── Dockerfile.simple
│       └── Dockerfile
└── atelier2/
    ├── monapp-volume/
    │   ├── app.py
    │   ├── requirements.txt
    │   ├── Dockerfile
    │   └── .dockerignore
    ├── site/
    │   └── index.html
    ├── monapp/
    │   ├── app.py
    │   ├── requirements.txt
    │   ├── Dockerfile
    │   └── .dockerignore
    └── docker-stack.yml
```

## Workshop 1: Building and Publishing Images

### 1. Flask Web App (`atelier1/app`)

The final `Dockerfile` orders instructions by change frequency: `requirements.txt` is copied and installed before `COPY . .`, so editing `app.py` reuses the cached dependency layer. The `.dockerignore` file excludes `.git`, `__pycache__`, `*.pyc`, and `.env` from the build context.

```bash
cd atelier1/app
docker build -t monapp:1.1 .
docker run -d --name web1 -p 8080:5000 monapp:1.1
curl http://localhost:8080
docker ps
docker history monapp:1.1
docker rm -f web1
```

Publish and verify the image from Docker Hub:

```bash
docker login
docker tag monapp:1.1 yassinebenmoussax/monapp:1.1
docker push yassinebenmoussax/monapp:1.1

docker rmi monapp:1.1 yassinebenmoussax/monapp:1.1
docker run -d --name hub -p 8082:5000 yassinebenmoussax/monapp:1.1
curl http://localhost:8082
docker rm -f hub
```

### 2. `ENTRYPOINT` vs `CMD` (`atelier1/ping`)

`ENTRYPOINT` fixes the executable (`ping -c 3`), while `CMD` supplies the default target (`127.0.0.1`). Passing an argument after the image name overrides `CMD`, and `--entrypoint` overrides `ENTRYPOINT`.

```bash
cd atelier1/ping
docker build -t monping .

docker run --rm monping
docker run --rm monping 8.8.8.8
docker run --rm --entrypoint echo monping salut
```

### 3. Layer Optimization (`atelier1/couches`)

`Dockerfile.trois` splits `apt-get update`, `apt-get install`, and `rm -rf /var/lib/apt/lists/*` into three `RUN` instructions, leaving cached package lists in earlier layers. `Dockerfile.un` chains them in a single `RUN` instruction so cleanup happens in the same layer.

```bash
cd atelier1/couches
docker build -f Dockerfile.trois -t couches:trois .
docker build -f Dockerfile.un -t couches:un .
docker images couches
docker history couches:trois
docker run --rm couches:un
```

### 4. Multi-Stage Go Build (`atelier1/go`)

`Dockerfile.simple` compiles and runs the server inside `golang:1.22`. The final `Dockerfile` compiles a static binary (`CGO_ENABLED=0`) in a `builder` stage and copies only `/hello` into `scratch`, removing the Go toolchain and OS shell from the final image.

```bash
cd atelier1/go
docker build -f Dockerfile.simple -t hello:simple .
docker build -t hello:multi .
docker images hello

docker run -d --name go1 -p 8081:8080 hello:multi
curl http://localhost:8081
docker rm -f go1
```

## Workshop 2: Storage and Networking

### 1. Persistent Counter Volume (`atelier2/monapp-volume`)

Version 2 of `monapp` stores the visit count in `/data/compteur.txt`. Mounting the named volume `compteur` at `/data` preserves the count after the container is deleted and recreated.

```bash
cd atelier2/monapp-volume
docker build -t monapp:2.0 .

docker volume create compteur
docker run -d --name web -p 8080:5000 -v compteur:/data monapp:2.0
curl http://localhost:8080
curl http://localhost:8080

docker rm -f web
docker run -d --name web -p 8080:5000 -v compteur:/data monapp:2.0
curl http://localhost:8080

docker rm -f web
docker run --rm -v compteur:/data alpine:3.20 cat /data/compteur.txt
docker volume rm compteur
```

### 2. Read-Only Bind Mount (`atelier2/site`)

Mounting the local `site/` directory into Nginx with `:ro` serves changes immediately without rebuilding an image, while blocking writes from inside the container.

```bash
cd atelier2
docker run -d --name site -p 8082:80 -v "$(pwd)/site:/usr/share/nginx/html:ro" nginx:alpine
curl http://localhost:8082
docker exec site touch /usr/share/nginx/html/test.html
docker rm -f site
```

### 3. Application Connected to Redis (`atelier2/monapp`)

Version 3 of `monapp` replaces the local file counter with `redis`. Both containers attach to a user-defined bridge network (`backnet`) so `web` resolves `redis` by container name via Docker's embedded DNS. Redis persists data in the `redis-data` volume with AOF enabled (`--appendonly yes`) and does not publish port `6379` to the host.

```bash
cd atelier2/monapp
docker build -t monapp:3.0 .

docker network create backnet
docker volume create redis-data

docker run -d --name redis --network backnet -v redis-data:/data redis:7-alpine redis-server --appendonly yes
docker run -d --name web --network backnet -p 8080:5000 -e REDIS_HOST=redis monapp:3.0

docker ps
curl http://localhost:8080
curl http://localhost:8080

docker rm -f redis
docker run -d --name redis --network backnet -v redis-data:/data redis:7-alpine redis-server --appendonly yes
curl http://localhost:8080

docker rm -f web redis
docker network rm backnet
docker volume rm redis-data
```

## Bonus: Docker Swarm Deployment

The `atelier2/docker-stack.yml` file defines a declarative Swarm stack (`monapp-stack`) for `web` and `redis`:

- **Stateless `web` replicas (`replicas: 3`)**: Moving the visit counter to Redis makes the Flask container stateless, so Swarm can scale `web` to three replicas behind its routing mesh on port `8080`.
- **Zero-downtime rolling updates (`order: start-first`, `parallelism: 1`)**: Swarm starts each new `web` task before stopping the old one.
- **Stateful `redis` singleton (`replicas: 1`)**: Redis runs as a single replica with `--appendonly yes` attached to `redis-data` to avoid split-brain state.
- **Private `overlay` network (`backnet`)**: Connects `web` and `redis` by service name (`REDIS_HOST=redis`) without exposing Redis on the host.

```bash
docker swarm init

cd atelier2/monapp
docker build -t monapp:3.0 .

cd ..
docker stack deploy -c docker-stack.yml monapp-stack
docker stack services monapp-stack
docker stack ps monapp-stack

docker stack rm monapp-stack
docker swarm leave --force
```

## Command Outputs

### Workshop 1

Flask app build, run, `curl`, `docker ps`, and `docker history`:

![Workshop 1 Flask app](screenshots/workshop1-app.png)

`ENTRYPOINT` and `CMD` behavior with `monping`:

![Workshop 1 ping](screenshots/workshop1-ping.png)

Layer comparison between `Dockerfile.trois` and `Dockerfile.un`:

![Workshop 1 layers](screenshots/workshop1-layers.png)

Multi-stage Go build comparison (`hello:simple` vs `hello:multi` on `scratch`):

![Workshop 1 Go multi-stage](screenshots/workshop1-go.png)

Push, remove, and pull-on-run verification against local `registry:2`:

![Workshop 1 registry](screenshots/workshop1-registry.png)

### Workshop 2

Persistent visit counter across container deletion (`monapp:2.0` + `compteur` volume):

![Workshop 2 volume](screenshots/workshop2-volume.png)

Read-only Nginx bind mount (`:ro` rejecting `touch`):

![Workshop 2 bind mount](screenshots/workshop2-bind-mount.png)

`monapp:3.0` connected to `redis:7-alpine` on `backnet` with `redis-data` persistence:

![Workshop 2 Redis](screenshots/workshop2-redis.png)

### Bonus: Docker Swarm

Swarm stack `monapp-stack` with `1/1` `redis` and `3/3` `web` replicas running:

![Bonus Docker Swarm](screenshots/bonus-swarm.png)

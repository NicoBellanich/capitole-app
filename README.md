# Go Hiring Challenge

This repository contains a Go application for managing products and their prices, including functionalities for CRUD operations and seeding the database with initial data.

## Project Structure

This project aims to follow hexagonal architecture.

1. **application/**: contains all application layer including all usecases needed and their golang structs.

2. **cmd/**: Contains the main application and seed command entry points.

   - `server/main.go`: The main application entry point, serves the REST API.
   - `seed/main.go`: Command to seed the database with initial product data.

3. **domain/**: Contains the application domain following hexagonal architecture. Holds domain errors, domain entities, and outbound ports.

4. **infrastructure/**: Contains infrastructure layer of hexagonal architecture. Holds `http` folder where all handlers exist, errors from infrastructure layer and api response util. This layer also includes `storage` where all needed for database connection, migrations, DB gorm and repositories exist.

Also added `cache` for improve performance responses and avoid extra raffic over database.

5. **internal/**: Is just for private folders, like mocks.

6. `.env`: Environment variables file for configuration.

7. **prometheus/** and **grafana/**: observability tools used for the project

## Setup Code Repository

1. Create a github/bitbucket/gitlab repository and push all this code as-is.
2. Create a new branch, and provide a pull-request against the main branch with your changes. Instructions to follow.

## Application Setup

- Ensure you have Go installed on your machine.
- Ensure you have Docker installed on your machine.
- Important makefile targets:
  - `make tidy`: will install all dependencies.
  - `make docker-up`: will start the required infrastructure services via docker containers. Like DB for storage and Metrics applications.
  - `make seed`: ⚠️ Will destroy and re-create the database tables.
  - `make test`: Will run the tests.
  - `make run`: Will start the application.
  - `make open-metrics`: Will open both grafana and prometheus UI useful for metrics visualization
  - `make docker-down`: Will stop the docker containers.

Follow up for the assignemnt here: [ASSIGNMENT.md](ASSIGNMENT.md)

## Assumptions

I keep all necessary infrastructure inside docker-compose like DB, metrics infrastructure and cache. And left `app` and `seed` outside just to keep everything as it was on beggining since I think is a good approach for the assessment. But other approach would be to put `app` and `seed` inside docker compose, with the `.env`variables inside too and run the whole system with `docker compose up`. In real world everything would be inside its own docker container and scaled and run isolated by some orchestator like k8.
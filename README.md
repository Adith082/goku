# goku

A fast, developer-friendly CLI tool for converting configuration files between JSON and YAML, and managing resources in a PostgreSQL database — all from your terminal.

---

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
  - [Phase 1: File Conversion](#phase-1-file-conversion)
  - [Phase 2: Resource Management](#phase-2-resource-management)
- [Project Structure](#project-structure)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

`goku` is a command-line tool built in Go that solves two problems developers face daily:

1. **Config file conversion** — instantly convert between JSON and YAML without online tools or manual reformatting
2. **Resource persistence** — save, retrieve, update, and delete arbitrary JSON/YAML resources in a PostgreSQL database directly from your terminal

Built with [Cobra](https://github.com/spf13/cobra) and [pgx](https://github.com/jackc/pgx), following Hexagonal Architecture principles to keep the codebase clean, testable, and extensible.

---

## Features

- Convert JSON → YAML and YAML → JSON in one command
- Guards against pointless same-format conversions with a clear error message
- Save any JSON or YAML file as a named resource in PostgreSQL
- Full CRUD: `save`, `get`, `list`, `update`, `delete`
- Auto-detects file format from extension — no flags needed for format input
- Structured error messages throughout — no silent failures
- Docker Compose setup for zero-friction local development

---

## Architecture

`goku` follows **Hexagonal Architecture (Ports & Adapters)**. The core domain never depends on external systems — it talks to interfaces (ports), and concrete implementations (adapters) fulfill those contracts.

```
cmd/                        → CLI layer (Cobra commands, flags, output)
  └── calls
service/                    → Business logic layer
  └── depends on interface
internal/port/              → Port: repository interface (the contract)
  └── implemented by
internal/adapter/postgres/  → Adapter: real PostgreSQL queries
  └── talks to
PostgreSQL
```

This means:
- The service layer has zero knowledge of PostgreSQL
- You can swap PostgreSQL for any other database by writing a new adapter
- The entire service layer is testable with a mock repository — no database required

---

## Prerequisites

- [Go](https://golang.org/dl/) 1.23 or higher
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (for local PostgreSQL)
- [Git](https://git-scm.com/)

---

## Installation

**Clone the repository:**

```bash
git clone https://github.com/Adith082/goku.git
cd goku
```

**Install dependencies:**

```bash
go mod tidy
```

**Build the binary:**

```bash
go build -o bin/goku .
```

Optionally move it to your PATH so you can run `goku` from anywhere:

```bash
# macOS / Linux
mv bin/goku /usr/local/bin/goku

# Windows (run as Administrator)
move bin\goku.exe C:\Windows\System32\goku.exe
```

---

## Configuration

**1. Start the local database:**

```bash
docker compose up -d
```

**2. Create your `.env` file** in the project root:

```bash
cp .env.example .env
```

The default `.env.example` contains:

```env
DATABASE_URL=postgres://goku:goku_secret@localhost:5432/goku_db?sslmode=disable
```

**3. Run database migrations:**

```bash
# Connect into the container and create the schema
docker exec -it goku_db psql -U goku -d goku_db
```

```sql
CREATE TABLE IF NOT EXISTS resources (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL UNIQUE,
    kind       VARCHAR(100) NOT NULL,
    data       JSONB        NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
\q
```

> The `.env` file is gitignored and should never be committed. Only `.env.example` is tracked.

---

## Usage

### Phase 1: File Conversion

Convert a JSON file to YAML:

```bash
goku -i config.json -o yaml
```

Convert a YAML file to JSON:

```bash
goku -i config.yaml -o json
```

**Flags:**

| Flag | Short | Description | Required |
|------|-------|-------------|----------|
| `--input` | `-i` | Path to input file (.json, .yaml, .yml) | Yes |
| `--output` | `-o` | Output format: `json` or `yaml` | No (default: `json`) |

**Error cases:**

```bash
# Same format — will error
goku -i config.json -o json
# Error: input file is already json — choose a different output format (got -o json)

# Missing input flag — will error
goku -o yaml
# Error: required flag(s) "input" not set
```

---

### Phase 2: Resource Management

> Requires Docker and a running PostgreSQL instance. See [Configuration](#configuration).

**Save a resource from a file:**

```bash
goku save -i resource.json
# ✓ Saved resource: id=1 name="resource" kind="generic"
```

**List all saved resources:**

```bash
goku list
# ID     NAME                 KIND            CREATED
# ------------------------------------------------------------
# 1      resource             generic         2025-01-01 10:00
```

**Get a resource by ID:**

```bash
goku get 1
# ID:      1
# Name:    resource
# Kind:    generic
# Created: 2025-01-01 10:00:00
```

**Update a resource by ID:**

```bash
goku update 1 -i updated.json
# ✓ Updated resource: id=1 name="resource"
```

**Delete a resource by ID:**

```bash
goku delete 1
# ✓ Deleted resource id=1
```

**Subcommand flags:**

| Command | Flag | Short | Description | Required |
|---------|------|-------|-------------|----------|
| `save` | `--input` | `-i` | Path to JSON or YAML file | Yes |
| `update` | `--input` | `-i` | Path to updated JSON or YAML file | Yes |
| `get` | — | — | Takes ID as positional argument | Yes |
| `delete` | — | — | Takes ID as positional argument | Yes |

---

## Project Structure

```
goku/
├── cmd/
│   ├── root.go                  # Root Cobra command, convert logic
│   └── resource.go              # save, get, list, update, delete commands
├── internal/
│   ├── config/
│   │   ├── model.go             # Config type definition
│   │   └── reader.go            # File reading and format detection
│   ├── convert/
│   │   └── converter.go         # JSON ↔ YAML conversion logic
│   ├── output/
│   │   └── writer.go            # stdout writer
│   ├── domain/
│   │   └── resource.go          # Core Resource entity
│   ├── port/
│   │   └── repository.go        # Repository interface (port)
│   └── adapter/
│       └── postgres/
│           ├── db.go            # Connection pool setup
│           └── repository.go    # PostgreSQL implementation (adapter)
├── service/
│   └── resource_service.go      # Business logic
├── config/
│   └── config.go                # App config and env loading
├── testdata/
│   ├── sample.json
│   └── sample.yaml
├── docker-compose.yml
├── Makefile
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

---

## Development

**Run without building:**

```bash
go run . -i testdata/sample.json -o yaml
```

**Using the Makefile:**

```bash
make build                                    # compile binary to bin/goku
make run FILE=testdata/sample.json FMT=yaml   # run with arguments
make test                                     # run all tests
make clean                                    # remove bin/

make db-up                                    # start PostgreSQL container
make db-down                                  # stop PostgreSQL container
```

**Run tests:**

```bash
go test ./... -v
```

**Database:**

```bash
# Start
docker compose up -d

# Stop
docker compose down

# Stop and wipe all data
docker compose down -v
```

---

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feat/your-feature-name`
3. Commit your changes using [Conventional Commits](https://www.conventionalcommits.org/):
   ```
   feat: add support for TOML output format
   fix: handle empty YAML files gracefully
   docs: update usage examples in README
   ```
4. Push to your fork: `git push origin feat/your-feature-name`
5. Open a Pull Request against `main`

---

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.

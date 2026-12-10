# Chripy

A REST API for a microblogging platform built with **Go** and **PostgreSQL**. Chripy allows users to create accounts, authenticate, publish short messages (chirps), and manage their content through HTTP endpoints.

## Features

- **User Management** – Create accounts and update user credentials.
- **Authentication** – Secure password hashing and JWT-based authentication.
- **Refresh Tokens** – Generate, refresh, and revoke authentication tokens.
- **Chirp Management** – Create, retrieve, and delete chirps.
- **Content Filtering** – Automatically filter predefined inappropriate words.
- **User Authorization** – Ensure users can only delete their own chirps.
- **Chirpy Red** – Support for premium account upgrades through webhook integration.
- **PostgreSQL Integration** – Persistent storage using PostgreSQL and SQL queries generated with sqlc.
- **HTTP Metrics** – Track file server requests and expose administrative metrics.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| PostgreSQL | Relational database |
| SQL | Database queries and migrations |
| sqlc | Type-safe Go database code generation |
| JWT | User authentication |
| Argon2id | Password hashing |
| UUID | Unique user and chirp identifiers |
| net/http | HTTP server and routing |

## API Endpoints

The server runs on port `8080` by default.

### Health & Administration

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/healthz` | Check API health |
| GET | `/admin/metrics` | View server metrics |
| POST | `/admin/reset` | Reset application metrics and development data |

### Users & Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/users` | Create a user account |
| PUT | `/api/users` | Update user credentials |
| POST | `/api/login` | Authenticate a user |
| POST | `/api/refresh` | Refresh an access token |
| POST | `/api/revoke` | Revoke a refresh token |

### Chirps

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/chirps` | Create a chirp |
| GET | `/api/chirps` | Retrieve all chirps |
| GET | `/api/chirps/{chirpID}` | Retrieve a chirp by ID |
| DELETE | `/api/chirps/{chirpID}` | Delete a chirp |

The chirp listing endpoint also supports filtering by author and sorting:

- `author_id` – Filter chirps by user UUID.
- `sort` – Sort by creation date using `asc` or `desc`.

Example:

`GET /api/chirps?sort=desc`

### Webhooks

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/polka/webhooks` | Process account upgrade events |

## Getting Started

### Prerequisites

Make sure you have the following installed:

- [Go](https://go.dev/dl/) (version 1.27.0 or compatible)
- [PostgreSQL](https://www.postgresql.org/)
- [Git](https://git-scm.com/)

### 1. Clone the repository

```bash
git clone https://github.com/PancakeMarquis/Chripy.git
cd Chripy
```

### 2. Configure environment variables

Create a `.env` file in the project root:

```env
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
JWT_SECRET=your-secret-key
POLKA_KEY=your-polka-api-key
```

Replace the placeholder values with your local PostgreSQL credentials and secret keys.

### 3. Set up the database

Create a PostgreSQL database named `chirpy`.

Apply the SQL migrations located in the project's `sql` directory before starting the application.

### 4. Install dependencies

```bash
go mod download
```

### 5. Run the application

```bash
go run .
```

The API will be available at:

`http://localhost:8080`

## Project Structure

```text
Chripy/
├── assets/                 # Static assets
├── internal/
│   ├── auth/               # Authentication utilities
│   └── database/           # Database access and generated code
├── sql/
│   ├── queries/            # SQL queries
│   └── schema/             # Database migrations
├── handler_chirps_create.go
├── handler_chirps_delete.go
├── handler_chirps_get.go
├── handler_users_create.go
├── handler_users_login.go
├── handler_users_update.go
├── handler_webhooks.go
├── main.go                 # Application entry point
├── go.mod
└── README.md
```

## Authentication

Chripy uses JWT access tokens and refresh tokens to manage authenticated sessions.

- Passwords are hashed using Argon2id before being stored.
- Access tokens are signed using a configurable JWT secret.
- Refresh tokens allow users to obtain new access tokens.
- Protected endpoints require a valid Bearer token.
- Users must own a chirp to delete it.

## Learning Objectives

This project provided practical experience with:

- Building REST APIs using Go.
- Implementing HTTP routing and request handling.
- Working with PostgreSQL and relational database design.
- Managing database queries with sqlc.
- Implementing JWT authentication and refresh token workflows.
- Hashing and validating passwords.
- Handling JSON requests and responses.
- Managing authorization and webhook integrations.

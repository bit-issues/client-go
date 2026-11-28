# client-go

`github.com/bit-issues/client-go` is the Go client library and shared wire-contract module for the BitIssues REST API. It ships a stateless HTTP client, an optional stateful session wrapper, and the request/response/query DTOs that define the API shape.

The root package name is `clientgo`. The module does not import backend internals, reads no environment variables, and writes nothing to disk.

- [client-go](#client-go)
  - [About The Project](#about-the-project)
    - [Built With](#built-with)
  - [Features](#features)
  - [Getting Started](#getting-started)
    - [Prerequisites](#prerequisites)
    - [Installation](#installation)
  - [Usage](#usage)
    - [Base URL](#base-url)
    - [Stateless Client](#stateless-client)
    - [Stateful Session](#stateful-session)
    - [Listing Tasks](#listing-tasks)
    - [Error Handling](#error-handling)
  - [Configuration](#configuration)
  - [API Surface](#api-surface)
    - [Stateless `Client`](#stateless-client-1)
    - [Stateful `Session`](#stateful-session-1)
  - [Wire Types](#wire-types)
  - [Scope and Limitations](#scope-and-limitations)
  - [Security](#security)
  - [Contributing](#contributing)
  - [License](#license)
  - [Contact](#contact)
  - [Acknowledgments](#acknowledgments)


## About The Project

BitIssues exposes a REST API for projects, tasks, comments, users, attachments, and authentication. This module keeps the wire contract and the Go access layer in one place:

- The shared DTOs give consumers a single source of truth for JSON fields, enums, and query parameters.
- The HTTP client handles base URL joining, bearer authentication, JSON encoding/decoding, and error classification.

The library covers reads and the three authentication exchange calls. It is intentionally not a full write client.

### Built With

- [Go](https://go.dev/) 1.25.7+
- [github.com/capcom6/go-restkit](https://github.com/capcom6/go-restkit) for HTTP transport and error classification

## Features

- **Two client styles.** Use the stateless `Client` when the caller owns credentials per call, or the stateful `Session` when the library should inject and rotate tokens in memory.
- **Read operations.** List projects, get a project, list tasks with filters, and get task details by ID or project/number.
- **Authentication exchanges.** `Login`, `Refresh`, and `Logout` are explicit in/out calls.
- **Refresh-once sessions.** `Session` refreshes a rejected access token at most once, retries the original request once, and serializes concurrent refreshes.
- **Typed errors.** Exported sentinels plus go-restkit's API, infrastructure, and internal error classification.
- **Shared wire DTOs.** Projects, tasks, comments, users, auth, attachments, queries, feeds, OAuth status, and passkeys.
- **No hidden state on disk.** Tokens live in memory or in caller-supplied values; persistence is the caller's responsibility.

## Getting Started

### Prerequisites

- Go 1.25.7 or newer.
- A BitIssues API base URL that includes the full path prefix, for example `https://bitissues.example/api/v1`.

### Installation

```bash
go get github.com/bit-issues/client-go
```

Then import the module with the package name `clientgo`:

```go
import clientgo "github.com/bit-issues/client-go"
```

## Usage

### Base URL

Pass the complete API prefix, including `/api/v1`. Endpoint paths such as `/projects` and `/auth/login` are appended verbatim, and the client adds no prefix of its own.

```go
client, err := clientgo.New("https://bitissues.example/api/v1")
```

An empty or whitespace-only base URL returns `clientgo.ErrInvalidBaseURL`; `New` and `NewSession` never panic.

### Stateless Client

The stateless client holds no token state. Every read receives an explicit `Auth` value, and an empty access token sends no bearer header.

```go
func listProjects(ctx context.Context) error {
    client, err := clientgo.New("https://bitissues.example/api/v1")
    if err != nil {
        return err
    }

    login, err := client.Login(ctx, "user@example.com", "secret")
    if err != nil {
        return err
    }

    projects, total, err := client.ListProjects(
        ctx,
        clientgo.Auth{AccessToken: login.Tokens.AccessToken},
    )
    if err != nil {
        return err
    }

    fmt.Println(total, projects)
    return nil
}
```

`Login` returns a `LoginResult` containing the token pair and the user profile. The stateless client never refreshes: a `401` is returned as-is.

### Stateful Session

`Session` stores both tokens in memory, injects the access token into reads, and refreshes once on a `401` before retrying the original request exactly once. It never logs in - seed it with tokens obtained elsewhere.

```go
session, err := clientgo.NewSession(
    "https://bitissues.example/api/v1",
    clientgo.Tokens{
        AccessToken:  access,
        RefreshToken: refresh,
    },
)
if err != nil {
    return err
}

projects, total, err := session.ListProjects(ctx)
if err != nil {
    return err
}

// Save the current pair after rotation.
tokens := session.Tokens()
```

A session with an empty refresh token is static-style: it never refreshes and surfaces a `401` as a go-restkit API error. On success, `Session.Logout` revokes the in-memory refresh token and clears both tokens; a failed revoke keeps them so the caller can retry.

### Listing Tasks

`ListTasksParams` maps to the API query parameters. Pagination lives in the embedded `PaginationOptions` (`*int`), and the optional scalar filters `Sort`, `Project`, `Author`, and `Search` are pointers: nil omits the parameter and a non-nil pointer renders the value, so a pointer to an empty string renders e.g. `sort=` or `search=` and the server treats it as its default (an empty search means no filter). The `Statuses`/`Priorities` slices are joined with commas by `ToQuery`; empty/nil slices omit, so server-side defaults apply.

```go
limit := 50
sort := "-created_at"
project := "backend-service"
q := "login"
tasks, err := session.ListTasks(ctx, clientgo.ListTasksParams{
    PaginationOptions: clientgo.PaginationOptions{Limit: &limit},
    Project:           &project,
    Statuses:          []string{"New", "In Progress"},
    Priorities:        []string{"Major", "Critical"},
    Search:            &q,
    Sort:              &sort,
})
if err != nil {
    return err
}

fmt.Println(tasks.Total, len(tasks.Items))
```

### Error Handling

Use the exported sentinels with `errors.Is`, and go-restkit helpers for status classification.

```go
import (
    "errors"

    restkit "github.com/capcom6/go-restkit"
    clientgo "github.com/bit-issues/client-go"
)

if errors.Is(err, clientgo.ErrSessionExpired) {
    // The refresh token was rejected; log in again.
}

apiErr, ok := restkit.AsAPIError(err)
if ok {
    fmt.Println(apiErr.StatusCode)
}
```

Available sentinels: `ErrInvalidBaseURL`, `ErrInvalidCredentials`, `ErrInvalidResponse`, and `ErrSessionExpired`.

- `ErrSessionExpired` means a refresh token was rejected (`401`, revoked or expired), or a read received a `401` while a logout was in progress.
- A generic `401` stays a go-restkit API error.
- `5xx` and transport failures keep their transient classification.

## Configuration

The library reads no environment variables or configuration files. All configuration is passed through constructors and options.

| Setting       | API                   | Default             | Notes                                                |
| ------------- | --------------------- | ------------------- | ---------------------------------------------------- |
| Base URL      | `New`, `NewSession`   | required            | Include the full prefix, e.g. `/api/v1`.             |
| HTTP client   | `WithHTTPClient`      | Fresh `http.Client` | Use to set timeouts, proxies, or a custom transport. |
| Access token  | `Auth.AccessToken`    | empty               | Empty means no bearer header.                        |
| Token pair    | `Tokens`              | empty               | Required for stored-token sessions.                  |
| Refresh token | `Tokens.RefreshToken` | empty               | Empty makes a session static-style.                  |

## API Surface

### Stateless `Client`

| Method                                     | Description                                             |
| ------------------------------------------ | ------------------------------------------------------- |
| `New(baseURL string, opts ...Option)`      | Creates a stateless client.                             |
| `Do(...)`                                  | Sends a request with an explicit `Auth`.                |
| `Login(ctx, email, password)`              | Exchanges credentials for tokens and a user profile.    |
| `Refresh(ctx, refreshToken)`               | Exchanges a refresh token for a rotated pair.           |
| `Logout(ctx, refreshToken)`                | Revokes a refresh token.                                |
| `ListProjects(ctx, auth)`                  | Returns projects and a total count.                     |
| `GetProject(ctx, auth, slug)`              | Returns one project by slug.                            |
| `ListTasks(ctx, auth, params)`             | Returns a filtered task page.                           |
| `GetTaskByID(ctx, auth, id)`               | Returns base task fields by ID.                         |
| `GetTaskByNumber(ctx, auth, slug, number)` | Returns base task fields by project and number.         |
| `GetTaskDetails(ctx, auth, id)`            | Returns a task with project, comments, and attachments. |

### Stateful `Session`

| Method                                                                                        | Description                                                 |
| --------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| `NewSession(baseURL string, tokens Tokens, opts ...Option)`                                   | Creates a session seeded with tokens.                       |
| `Do(...)`                                                                                     | Sends a request with the in-memory access token.            |
| `Tokens()`                                                                                    | Returns a snapshot of the current token pair.               |
| `Logout(ctx)`                                                                                 | Revokes the in-memory refresh token and clears both tokens. |
| `ListProjects`, `GetProject`, `ListTasks`, `GetTaskByID`, `GetTaskByNumber`, `GetTaskDetails` | Same reads as `Client`, without an `Auth` argument.         |

## Wire Types

DTOs are plain structs with JSON tags. Query types are plain structs with query tags.

| File                | Types                                                                                                                                                |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dto_project.go`    | `Project`, `ProjectRequest`, `ProjectUpdateRequest`, `ProjectListResponse`                                                                           |
| `dto_task.go`       | `TaskResponse`, `TaskDetailsResponse`, `TaskListResponse`, `TaskCreateRequest`, `TaskUpdateRequest`                                                  |
| `dto_comment.go`    | `CommentResponse`, `CommentCreateRequest`, `CommentUpdateRequest`                                                                                    |
| `dto_user.go`       | `UserBrief`, `UserBriefList`, `UpdateRequest`, `ListResponse`                                                                                        |
| `dto_auth.go`       | `LoginRequest`, `LoginResponse`, `RefreshRequest`, `RefreshResponse`, `LogoutRequest`, `UserResponseDTO`, `RegisterRequest`, `ChangePasswordRequest` |
| `dto_attachment.go` | `AttachmentResponse`, `AttachmentUploadRequest`, `AttachmentUploadResponse`, `AttachmentDownloadResponse`                                            |
| `dto_query.go`      | `PaginationQuery`, `SortQuery`, `TaskListQuery`, `FeedQuery`, `ListFilter`, `SearchQuery`                                                            |
| `dto_feed.go`       | `HistoryChangeResponse`, `HistoryEntryResponse`, `FeedResponse`                                                                                      |
| `dto_oauth.go`      | `AuthorizeResponse`, `StatusResponse`                                                                                                                |
| `dto_passkey.go`    | `CredentialResponse`, `RenameRequest`                                                                                                                |

The `Priority`, `Kind`, `Status`, and `Sort` enums live in `domain.go` and expose `IsValid`; `AllStatuses`, `AllPriorities`, and `AllSorts` return their valid values in canonical order. Credential value types `Auth`, `Tokens`, and `LoginResult` also live there.

## Scope and Limitations

- The HTTP client exposes reads plus `Login`, `Refresh`, and `Logout`. It has no create, update, delete, or task-transition methods.
- Write-request DTOs exist for the shared wire contract, but the client does not send them.
- `Session` has no password path and never logs in.
- Token persistence is outside the library. The caller decides where and how to store credentials.
- Task details can include attachment DTOs with a `download_url`; callers that expose results to other systems should decide whether to surface those URLs.

## Security

- Passwords travel only in the `Login` request body (request side); this is not a guarantee that passwords never appear in errors - see below.
- The library performs no logging and writes nothing to disk.
- A failed `Login` can include the server's response body in the returned error. go-restkit shows only the first 512 runes of that body in the error string, but retains up to 1 MiB in `*restkit.APIError` via `RawBody()`. If an API echoes the submitted password, it could appear there; do not log raw `Login` errors.
- Tokens are passed explicitly through `Auth` (`Auth.AccessToken`), `Tokens`, `LoginResult`, `Refresh(refreshToken)`, `Logout(refreshToken)`, or held in memory by `Session`.
- No error message generated by this library contains a token value, but server error bodies are passed through verbatim in `*restkit.APIError`: the error string shows only the first 512 runes of the body while `RawBody()` exposes the full body (up to 1 MiB). A server that echoes a submitted password or refresh token in an error response can surface it in the error string or the retained body, so do not log raw errors. `Client.Refresh` replaces a `401` refresh-token rejection with `ErrSessionExpired`; `Logout` does not convert `401`.
- Credential storage is the caller's responsibility.

## Contributing

Contributions are welcome through issues and pull requests against the `master` branch.

```bash
make deps    # go mod download
make fmt     # golangci-lint fmt
make lint    # golangci-lint run --timeout=5m
make test    # go test -race -shuffle=on -count=1 -covermode=atomic -coverpkg=./... ./...
make build   # go build ./...
```

CI runs lint and tests on pushes and pull requests to `master`.

For local development alongside a consumer, use a gitignored `go.work` in the consumer repository. Add this module with a multiline `use` block (each path on its own line) or with `go work init . ../client-go`. Verify the pinned module from the proxy with `GOWORK=off` in the consumer repository. Never commit a `go.work` or a `replace` directive.

## License

Distributed under the Apache License 2.0. See [LICENSE](LICENSE) for the full text.

## Contact

- Repository: [github.com/bit-issues/client-go](https://github.com/bit-issues/client-go)
- Issues: [github.com/bit-issues/client-go/issues](https://github.com/bit-issues/client-go/issues)

## Acknowledgments

- [github.com/capcom6/go-restkit](https://github.com/capcom6/go-restkit) for the HTTP client and error taxonomy.
- [Best-README-Template](https://github.com/othneildrew/Best-README-Template) for the document structure.

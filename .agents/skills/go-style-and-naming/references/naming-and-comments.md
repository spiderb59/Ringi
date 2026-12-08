# Naming, Initialisms, and Doc Comments

## Initialisms Table

| Term | Unexported | Exported |
| :--- | :--- | :--- |
| ID | `orderID` | `OrderID` |
| URL | `baseURL` | `BaseURL` |
| HTTP | `httpClient` | `HTTPClient` |
| JSON | `jsonBody` | `JSONBody` |
| SQL | `sqlQuery` | `SQLQuery` |
| API | `apiKey` | `APIKey` |

## Getter Naming

Go omits the `Get` prefix on simple getters:

- `order.Status()` (not `order.GetStatus()`)
- `order.SetStatus(s)` for setters

## Variable Naming Scope

Keep variable names proportional to scope length:

- Loop / short block (`1`–`5` lines): `i`, `k`, `v`, `err`
- Function scope: `orderID`, `ctx`, `cfg`
- Package / exported scope: descriptive nouns (`ErrNotFound`, `DefaultTimeout`)

## Sources

- Google Go Style Guide: Guide & Decisions (`google.github.io/styleguide/go`)
- Go Code Review Comments: Initialisms, Receiver Names, Package Names, Doc Comments (`go.dev/wiki/CodeReviewComments`)
- Effective Go: Names, Commentary (`go.dev/doc/effective_go`)

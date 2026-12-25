# tiny-factory-go-smoke

Throwaway Go bookmark HTTP API used for a cold-start smoke test of Tiny Factory with a custom Go worker image.

## Endpoints

1. `GET /healthz` returns service status.
2. `GET /bookmarks` lists stored bookmarks.
3. `POST /bookmarks` creates a bookmark from JSON `{"title": "...", "url": "..."}`.
4. `GET /bookmarks/{id}` fetches a single bookmark.
5. `DELETE /bookmarks/{id}` removes a bookmark.

## Local checks

```sh
go vet ./...
go test ./...
```

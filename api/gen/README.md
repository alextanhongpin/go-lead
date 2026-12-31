# api/gen

## Overview

Generated output of `make openapi` (`go run ./cmd/bundle -in api/docs/openapi.yaml -out api/gen -pkg apiclient`). Do not edit by hand; edit `api/docs` and regenerate. `make openapi` first deletes every file here except `README.md`, so the READMEs are the only hand-written files. `make check-generated` fails if this directory is out of date.

The directory itself holds the bundled spec (`openapi.yaml`, `openapi.json`) and the Redoc page (`index.html`, which has the spec inlined but loads the Redoc script from cdn.jsdelivr.net). [`api/embed.go:Docs`](../README.md) embeds all three, and `cmd/app` serves them at `/docs/`.

## Subdirectories & Boundaries

- apiclient: [`./apiclient/README.md`](./apiclient/README.md) - Generated Go HTTP client SDK for the API (`Client`, `AuthResource`, `MeResource`, `LeadsResource`, `FormsResource`, `PublicResource`, per-operation response and error types).
- apiclientmodel: [`./apiclientmodel/README.md`](./apiclientmodel/README.md) - Generated Go schema models (`User`, `CreateUserRequest`, `LoginRequest`, `Token`, `SignupResult`, the lead and form schemas, `Error`) used only by `api`.

## Verification

- Run: `make check-generated`

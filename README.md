# ttsu-sync-server

A self hosted sync server for [ッツ Ebook Reader](https://github.com/Minnowo/ebook-reader).

## Requirements

- [Go](https://go.dev/) matching the version in `go.mod`
- `make` (optional, the Makefile targets are thin wrappers)

The web UI (`src/ui/static/index.html`) is a single static HTML file with inline CSS/JS - no build step, no Node.js needed. It's embedded directly into the server binary at build time (`src/ui/serve.go`) and served as-is.

## Build

```sh
make build-site
# or directly:
go build -o main.o ./main.go
```

For local development:
```sh
make run
```

## Configure

The `run` command accepts flags (or equivalent env vars) - no need to edit any source:

| Flag                | Env Var                  | Default       | Description                                                                                          |
| -------------------- | ------------------------- | ------------- | ----------------------------------------------------------------------------------------------------- |
| `--host`             | `TTSU_HOST`               | `0.0.0.0`     | Address to listen on                                                                                  |
| `--port`              | `TTSU_PORT`                | `8080`        | Port to listen on                                                                                     |
| `--hmac-secret`       | `TTSU_HMAC_SECRET`         | `change-me`   | Secret used to sign auth tokens. **Must** be changed before running anywhere other than localhost - leaving it as-is lets anyone forge a valid session/API key |
| `--storage-folder`    | `TTSU_STORAGE_FOLDER`      | `./data`      | Folder uploaded book data is written to                                                              |
| `--temp-folder`       | `TTSU_TEMP_FOLDER`         | `./tmp`       | Folder used for temporary files during upload                                                        |
| `--max-upload-size`   | `TTSU_MAX_UPLOAD_SIZE`     | `52428800`    | Maximum accepted upload size in bytes (default 50 MB)                                                |
| `--form-memory-size`  | `TTSU_FORM_MEMORY_SIZE`    | `52428800`    | Maximum multipart form data kept in memory (in bytes) before spilling to `--temp-folder` (default 50 MB) |
| `--require-auth`      | `TTSU_REQUIRE_AUTH`        | `true`        | Require authentication on protected routes             |

The server logs a warning on startup if `--hmac-secret`/`TTSU_HMAC_SECRET` is left at its default value.

## Run

```sh
./main.o run
# or, configured via flags:
./main.o run --host 0.0.0.0 --port 8080 --hmac-secret "$(openssl rand -hex 32)"
```

## Docker

To build and run the image:
```sh
# build the image
docker build -t ttsu-sync-server .

# make the data folder so it has correct permissions
mkdir ./data
chown 65532:65532 -R ./data

# create your user
docker run --rm -it -v ./data:/data ttsu-sync-server create-user -u yourName -p yourPassword

# run the server
docker run --name ttsu-sync-server -d \
  -p 8080:8080 \
  -v ./data:/data \
  -e TTSU_HMAC_SECRET="$(openssl rand -hex 32)" \
  ttsu-sync-server run
```

## Create a user + API key

1. Create an account:

   ```sh
   ./main.o create-user -u <username> -p <password>
   ```

2. Open the server in a browser (e.g. `http://127.0.0.1:8080`) and log in with that account.
3. Give the key a name and click generate.
4. Use the API key as the Client Secret option in ttsu and the server host as the Client ID.

## API

These are the APIs used by ttsu, and require an API key to authenticate.

| Method | Path                | Description                     |
| ------ | ------------------- | ------------------------------- |
| GET    | `/file/{fileId}`    | Read a file's data              |
| GET    | `/list/{folderId}`  | List a folder's contents        |
| POST   | `/folder`           | Create (or get) a folder        |
| POST   | `/file`             | Upload/replace a file           |
| POST   | `/delete/{id}`      | Delete a file or folder by ID   |

These are the APIs used by the web UI.

| Method | Path                | Description               |
| ------ | --------------------| ------------------------- |
| GET    | `/user/keys`        | List this user's API keys |
| POST   | `/user/key`         | Create a new API key      |
| POST   | `/user/key/revoke`  | Revoke an API key         |


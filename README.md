# butla

butla is a simple URL shortening service written in Go, built in Docker. It is made for speed and nothing else.

There's no way to create a link through it. The links live in a config file that's read once at startup, so adding one is an edit and a restart.

- ❌ No UI
- ❌ No GUI
- ❌ No CLI
- ❌ No API
- ❌ No container networking
- ❌ No database
- ✅ Simple in-memory configuration
- ✅ Stupid simple
- ✅ Stupid fast

## Deployment

1. Create a `config.yaml` file (see [`config.example.yaml`](config.example.yaml))

2. Run with Docker:
   ```bash
   docker run -p 8080:8080 -v $(pwd)/config.yaml:/app/config.yaml ghcr.io/dbut2/butla
   ```

3. Or use Docker Compose:
   ```yaml
   services:
     butla:
       image: ghcr.io/dbut2/butla
       ports:
         - "8080:8080"
       volumes:
         - ./config.yaml:/app/config.yaml
   ```

## Redirection

For a given request to {DOMAIN}/{PATH}, the first item in this list found in the config will be returned with a temporary redirect (307):

1. {DOMAIN}/{PATH}
2. {DOMAIN}/default
3. default/{PATH}
4. default/default

If a domain has its own `default`, it never reaches the paths under the top level `default`. If nothing matches it's a 404.

Paths in the config start with a `/` and don't end with one. A trailing slash or query string on the request is ignored, and so are the port and capitals in the domain.

## Licence

[MIT](LICENSE)

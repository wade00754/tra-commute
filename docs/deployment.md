# Deployment guide

The [published Compose configuration](../docker-compose.yml) runs TRA Commute on the host's loopback interface at `127.0.0.1:8082`. The application listens on port `8080` inside the container. Choose either Docker Compose or 1Panel to manage the service.

## Configure TDX

Create an API client in the [TDX portal](https://tdx.transportdata.tw/) with access to Taiwan Railways v3 timetables and live train data. Check the request quota for your plan.

| Variable | Purpose |
| --- | --- |
| `TDX_CLIENT_ID` | TDX API client ID |
| `TDX_CLIENT_SECRET` | TDX API client secret |
| `DEMO` | Set to `0` for TDX or `1` for fictional schedules |
| `TDX_CACHE_DIR` | Optional timetable directory, set to `/data/timetables` by Compose |

Keep credentials in the deployment environment. Never commit a populated environment file or paste credentials into the Compose YAML. Recreate the container after changing environment variables.

## Docker Compose

Save [docker-compose.yml](../docker-compose.yml) and [.env.example](../.env.example) in the same directory. For a new installation, create an environment file and enter the two credentials. Leave `DEMO=0`.

```sh
cp .env.example .env
chmod 600 .env
```

If the image is private, run `docker login ghcr.io -u YOUR_GITHUB_USERNAME` and enter a classic personal access token with package read access (`read:packages`) at the password prompt. The account must have access to the package.

```sh
docker compose pull
docker compose up -d
docker compose ps
```

To build from a local checkout instead, run `docker compose -f compose.local.yaml up -d --build` with the same environment file. Include `-f compose.local.yaml` in subsequent Compose commands for that build.

## 1Panel

1. If the image is private, add the GHCR credentials under container registries.
2. Create a Compose project named `tra-commute` and paste the [Compose file](../docker-compose.yml) into the editor.
3. Set `DEMO`, `TDX_CLIENT_ID`, and `TDX_CLIENT_SECRET` in the project's environment settings.
4. Deploy the project. Use the container's actual name from 1Panel when running Docker commands on the host.

## Verify the deployment

Run these checks on the host from the Compose directory.

```sh
curl -fsS http://127.0.0.1:8082/health
docker compose exec -T tra-commute /app/tra-commute check-tdx
```

The health endpoint returns `{"ok":true}` when HTTP is available. The second command bypasses the timetable cache and prints the number of usable train segments for today. Skip it in demo mode. With 1Panel, run `docker exec CONTAINER_NAME /app/tra-commute check-tdx` from the host.

Open the home page and search for a trip. If schedules fail to load, inspect `docker compose logs --tail 30`. Check credentials and API permissions for HTTP 401 or 403, and the TDX quota for HTTP 429. A timetable failure does not switch the app to demo data.

## HTTPS access

Serve the application at the root of a dedicated hostname so the API, manifest, and icons resolve correctly. Keep the host port bound to loopback and restrict access to protect the TDX quota.

### Tailscale Serve

On a host connected to the tailnet, inspect `sudo tailscale serve status` before selecting an unused HTTPS port. For example, to forward HTTPS port 8082 to the local app, run

```sh
sudo tailscale serve --bg --https=8082 http://127.0.0.1:8082
sudo tailscale serve status
```

Confirm the endpoint is tailnet-only. From an authorized device, open the printed HTTPS URL including its port and check `/health`. If the host check succeeds but the device cannot connect, verify the device connection and tailnet access rules.

When changing the Compose host port, update the proxy target to match. Keep the container port at 8080. If you also change the HTTPS port, verify the new URL before removing the old listener with `sudo tailscale serve --https=8082 off`. See the [Serve reference](https://tailscale.com/docs/reference/tailscale-cli/serve).

### Caddy or OpenResty

For Caddy on the host, replace the example hostname and generate a password hash with `caddy hash-password` to replace `HASH`.

```caddy
rail.example.com {
    basic_auth {
        rider HASH
    }
    reverse_proxy 127.0.0.1:8082
}
```

For OpenResty, configure HTTPS and authentication with the same upstream. A containerized proxy on a shared Docker network can use `http://tra-commute:8080`.

## Updates and rollback

Pushes to the main branch publish `latest`, `main`, and a commit-specific image tag. Git tags also trigger publication. Deployment is a separate step.

For older installations, align the health check with `/app/tra-commute healthcheck` and verify the volume and cache directory against the current Compose file. Preserve the deployment's port mapping and credentials.

Run `docker compose pull` followed by `docker compose up -d`, or pull the image and recreate the project in 1Panel. Repeat the deployment checks. To roll back, replace `latest` with a previously published `sha-xxxxxxx` tag and repeat the update.

## Timetable cache

Compose mounts the named volume `timetable-data` at `/data`. The server saves a snapshot for each requested travel date and prunes expired dates during subsequent timetable lookups. A schedule downloaded in advance may miss later revisions.

To refresh a date, stop the service, remove only its `timetables/tra-YYYY-MM-DD.json` file from the volume, and restart. The next search downloads that day's schedule. Use `docker compose down` to stop and remove containers while keeping the volume.

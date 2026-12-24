# TRA Commute

Compare Taiwan Railways trips between **North Hsinchu and Neili** in either direction. The planner shows direct trains, connections along the line, and trips that double back through Hsinchu or Taoyuan. It uses timetables and live delay reports from [TDX](https://tdx.transportdata.tw/).

The interface is in Traditional Chinese. A single Go binary serves the page, icons, and route API.

## Try the demo

With Go 1.26, run the following from the repository root and open [localhost:8080](http://localhost:8080). Demo trains are fictional and require no credentials.

```sh
DEMO=1 go run .
```

In PowerShell, use `$env:DEMO = "1"; go run .`. Remove the variable with `Remove-Item Env:DEMO` when switching to real data.

To build and run with Docker Compose, open [localhost:8082](http://localhost:8082) after starting the container.

```sh
DEMO=1 docker compose -f compose.local.yaml up -d --build
```

Stop the demo with `docker compose -f compose.local.yaml down`. For real schedules, follow the [deployment guide](docs/deployment.md) to configure TDX and run the published image.

## Compare trips

Choose a direction, departure date and time, and a minimum transfer time of 1–30 minutes. Dates use Taiwan local time, from today through seven days ahead.

- Trips must arrive within three hours of the requested start time and can include up to three transfers. Searches that cross midnight include the next day's timetable.
- Results favor earlier arrival, then fewer transfers, then later departure. Travel time includes connection waits and starts when you board.
- The planner drops a trip if another leaves at least as late, arrives at least as early, and requires no more transfers. A slower direct train can still appear alongside a faster connection. For identical times and transfer counts, the planner prefers the trip with the longest minimum connection.
- Expand a trip to see each train's origin and destination. For local and fast local trains, the planner may suggest riding to Hsinchu or Taoyuan to board the same train earlier. It selects the latest feasible feeder train. Seating is not guaranteed.

## Live delays

For today's searches, the server requests live reports on demand and caches successes and failures for 60 seconds. Refreshing keeps the original search time. Choosing to depart now moves it to the current time. There is no background polling.

The planner applies reported delays to departures and arrivals before checking connections. It only uses reports for trains that have started service and are still expected at the boarding station. Missing reports, reports older than five minutes, and live service failures leave scheduled times in effect. Future dates and demo searches skip live requests.

Check station announcements and ticket conditions before traveling. The planner does not verify cancellations, platforms, seat availability, boarding restrictions, or fares for backtracking.

## Add to your home screen

Open the deployed HTTPS site in Safari on iPhone or Chrome on Android. Choose **Add to Home Screen** from the Share menu or browser menu. If an existing shortcut shows a letter or character, remove it and add the page again after updating the server.

## Development

Run `go test ./...` and `go vet ./...` from the repository root. The [publish workflow](.github/workflows/docker-publish.yml) also runs race checks and a container smoke test before publishing Linux images for amd64 and arm64.

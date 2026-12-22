# Capture Maps

Monorepo for Capture Maps: a backend API (this directory) and its [frontend](./ui) UI.

## Backend API

This API captures detailed images of an area
using [Google Maps Static API](https://developers.google.com/maps/documentation/maps-static/overview)

> This API is intended to be consumed by the UI in [`./ui`](./ui). However, it may be consumed by other systems as is.

## Setup

1. Create `configs/config.toml` in the project root and store Google Maps Static API

   ```bash
   cd configs/; cp config.toml.template config.toml
   ```
2. Run project

   `go run ./cmd/capturemapsapi`

### Docker Dev
Set `GOOGLE_MAPS_API_KEY` in deploy/docker-compose.yml
```bash
cd deploy
docker compose up --build -d
```

### Docker Prod
Set the image tag and `GOOGLE_MAPS_API_KEY` in `deploy/.env`
```bash
cd deploy
cp .env.template .env && chmod 600 .env
docker compose -f docker-compose.prod.yml up -d
```
Set `GOOGLE_MAPS_BROWSER_KEY` as well to serve the UI from the same container. Use a separate key
for it, restricted by HTTP referrer, because browsers receive it.

The API listens on `127.0.0.1:9002` only. Every capture is billed to your key, so put a TLS
reverse proxy with authentication in front, and have it append to `X-Forwarded-For`.

### Automatic updates
`deploy/auto-update/` keeps a Linux host with Docker, systemd and `cosign` on the latest image.
Every night it verifies the image signature, installs the new version, and returns to the previous
one if the new one isn't healthy. Settings are read from `/opt/capture-maps/.env`.

## Frontend UI

![Capture Maps UI](docs/assets/ui.png)

```bash
cd ui
cp .env.template .env   # set the browser key; the API host defaults to a local backend
npm ci
npm start
```

## Sample request

```http request
POST /print
Content-Type: application/json

{
    "lat": 30.316963, 
    "lng": 78.032560,
    "zoom": 15,
    "radius": 5
}
```

## Sample Response

![sample response](./docs/assets/response.png)

```http response
Access-Control-Allow-Origin: *
Content-Type: image/png
Transfer-Encoding: chunked
```

### Limits

- `radius` is capped at `5` (worst case `(2*5-1)^2 = 81` tiles per request) to bound outbound Google Maps API calls per request.
- Each client IP is rate limited (a small burst, then throttled) to prevent a single caller from running up the Google Maps API bill.
  Behind a reverse proxy, set `TRUSTED_PROXIES` to its CIDR, or all clients share one limit.
- Only one capture runs at a time; further requests get a `503` with `Retry-After`.

- Google doesn't offer `satellite` and `hybrid` to accounts billed in the EEA
  ([details](https://developers.google.com/maps/comms/eea/maps-static)). Those requests get a `400`.

> What about the watermark?
> According to [Google Maps Platform Terms of Service](https://cloud.google.com/maps-platform/terms),
> the branding, logos, and copyright and trademark notices can not be removed. :'(

## How does it work?

1. Latitude and longitudes are converted to Google maps tile coordinates (the first tile is the
   centre)
2. The specification (the level of details and area it covers) is defined by the combination
   of `zoom`, `scale` , and `pixels` (`scale` and `pixels` are internally configured)
3. The tiles coordinate around the center tile is calculated using the `radius`. The `radius` is
   number of tiles from the center tile (inclusive)
4. The tiles are then joined together and to construct a single detailed image
5. Then do the same north and south to the center row

For example, the centre row of the complete grid consists individual tiles collected from west to
east with length `2 * radius - 1`

| c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 |
|---|---|---|---|---|---|---|---|---|
|   ![](docs/assets/c1.png)  |   ![](docs/assets/c2.png)  |  ![](docs/assets/c3.png)   | ![](docs/assets/c4.png)  |   ![](docs/assets/c5.png)  | ![](docs/assets/c6.png) | ![](docs/assets/c7.png) | ![](docs/assets/c8.png)  | ![](docs/assets/c9.png) |

After stitching the tiles we get the centre row
![](docs/assets/merge.png)

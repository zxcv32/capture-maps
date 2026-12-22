# Capture Maps

Turn any area on Google Maps into **one large, detailed image**. Pick a place, choose the level of
detail, and Capture Maps fetches the map tiles around it and stitches them into a single PNG of up to
4608 x 4608 pixels.

[![Demo: pick an area, zoom in, press Capture and get one large image](docs/assets/demo.webp)](https://github.com/zxcv32/capture-maps/blob/main/docs/assets/demo.mp4)

*Recorded from the running app, with the waiting time sped up.
[Watch the video](https://github.com/zxcv32/capture-maps/blob/main/docs/assets/demo.mp4).*

## Status

The app works, but there is **no public instance**. Every tile is billed to the owner's Google
account, and Google's terms restrict downloading its maps. To try it, [run it yourself](#run-it) with
your own Google Maps key.

| Map type | Status |
|---|---|
| Road map, terrain | Works |
| Satellite, hybrid | Not available to Google accounts billed in the EEA, [removed by Google in July 2025](https://developers.google.com/maps/comms/eea/maps-static) |

Satellite captures were the original idea. This one is from 2022, before the change
([full size, 4608 x 4608, 43 MB](https://github.com/zxcv32/capture-maps/blob/main/docs/assets/response.png)):

[![Satellite capture of Dehradun, India, made in 2022](docs/assets/satellite-2022.jpg)](https://github.com/zxcv32/capture-maps/blob/main/docs/assets/response.png)

## How it works

1. The centre of the map is converted from latitude and longitude to a tile position.
2. The `radius` sets how many tiles to fetch in each direction, counting the centre tile. The result
   is a square of `2 * radius - 1` tiles per side.
3. Each tile is fetched from the
   [Google Maps Static API](https://developers.google.com/maps/documentation/maps-static/overview)
   at 512 x 512 pixels.
4. The tiles are joined into rows from west to east, then the rows from north to south.

For example, these nine tiles make the centre row of a `radius` 5 capture:

| c1 | c2 | c3 | c4 | c5 | c6 | c7 | c8 | c9 |
|---|---|---|---|---|---|---|---|---|
| ![](docs/assets/c1.png) | ![](docs/assets/c2.png) | ![](docs/assets/c3.png) | ![](docs/assets/c4.png) | ![](docs/assets/c5.png) | ![](docs/assets/c6.png) | ![](docs/assets/c7.png) | ![](docs/assets/c8.png) | ![](docs/assets/c9.png) |

Stitched together:

![The nine tiles joined into one row](docs/assets/merge.png)

| Radius | Tiles | Image size |
|---|---|---|
| 1 | 1 | 512 x 512 |
| 2 | 9 | 1536 x 1536 |
| 3 (default) | 25 | 2560 x 2560 |
| 4 | 49 | 3584 x 3584 |
| 5 (maximum) | 81 | 4608 x 4608 |

**Built with** Go for the API, and React with Vite for the UI. Both ship in one container image with
no operating system inside.

## Run it

You need Docker and two Google Maps keys. Keep them separate, because browsers can see the second one:

| Key | Google API | Restrict it by |
|---|---|---|
| `GOOGLE_MAPS_API_KEY` | Maps Static API | Your server's IP address |
| `GOOGLE_MAPS_BROWSER_KEY` | Maps JavaScript API | Your site's address (HTTP referrer) |

**Set a daily quota for both APIs in Google Cloud first.** Each tile is one billable request, so the
quota is what limits your bill.

```bash
git clone https://github.com/zxcv32/capture-maps.git
cd capture-maps/deploy
cp .env.template .env && chmod 600 .env   # set both keys and CAPTURE_MAPS_TAG=main
docker compose -f docker-compose.prod.yml up -d
```

Then open <http://localhost:9002>. Without the browser key, only the API runs.

The app has no login and listens on `127.0.0.1` only. To reach it from elsewhere, put a TLS reverse
proxy with authentication in front, and have it append to `X-Forwarded-For`.

### Automatic updates

[`deploy/auto-update/`](https://github.com/zxcv32/capture-maps/tree/main/deploy/auto-update) keeps a
Linux host with Docker, systemd and `cosign` on the latest image. Every night it verifies the image
signature, installs the new version, and returns to the previous one if the new one isn't healthy. It
expects its files and `.env` in `/opt/capture-maps`.

### Development

```bash
# API on http://localhost:8090
cp configs/config.toml.template configs/config.toml   # set api_key
go run ./cmd/capturemapsapi

# UI on http://localhost:3000, in a second terminal
cd ui
cp .env.template .env                                 # set the browser key
npm ci
npm start
```

## API

```http
POST /print
Content-Type: application/json

{
  "lat": 30.316963,
  "lng": 78.032560,
  "zoom": 15,
  "radius": 5,
  "mapTypeId": "roadmap"
}
```

The response is an `image/png`. All fields are required:

| Field | Allowed values |
|---|---|
| `lat` | -90 to 90 |
| `lng` | -180 to 180 |
| `zoom` | 0 to 21 |
| `radius` | 1 to 5 |
| `mapTypeId` | `roadmap`, `terrain`, `satellite`, `hybrid` |

### Limits

- `radius` is capped at 5, so one request makes at most 81 Google Maps calls.
- Each client IP gets a small burst of requests, then one every 5 seconds. Behind a reverse proxy, set
  `TRUSTED_PROXIES` to its CIDR, or all clients share one limit.
- Only one capture runs at a time. Further requests get a `503` with `Retry-After`.
- A map type that Google doesn't offer to your account gets a `400`.

## Google's terms

You run this with your own Google key and are responsible for complying with the
[Google Maps Platform Terms of Service](https://cloud.google.com/maps-platform/terms). They restrict
bulk downloads, storing map content and creating content from it. Google's logo and copyright notices
must stay visible, so this project doesn't remove them.

## License

[GPL-3.0](https://github.com/zxcv32/capture-maps/blob/main/LICENSE)

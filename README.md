## About
Sample Go app to test the [Railway OTEL resource detector](https://github.com/kartikgola/opentelemetry-resource-detector-railway).

It runs the detector on startup, prints what it found, and starts a tiny HTTP server so you can check the same thing after deploying.

App is hosted on Railway at https://amused-purpose-production-4ac8.up.railway.app

## What it shows
- The resource attributes the detector picked up (`cloud.provider`, `service.name`, `railway.project.id`, `vcs.ref.head.name`, etc.)
- Every raw `RAILWAY_*` env var Railway injects, so you can see what the detector uses vs. what it skips

## Endpoints
- `GET /` - both of the above, as plain text

## Run locally
```
go run .
```
Without Railway env vars set, you'll see an empty resource - that's expected, the detector only reports something when it detects it's actually running on Railway.

## Deploy
```
railway up
```
Or connect the service to this GitHub repo for auto-deploys on push to `main`.

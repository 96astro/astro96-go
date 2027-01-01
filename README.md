# 96Astro API client for Go

The client for the [96Astro API](https://96astroapi.com): kundli, panchang, horoscopes, matching, numerology, Western charts, and PDF and audio reports. It has one method for each capability and uses only the standard library. It needs Go 1.21 or later.

Status: generated from the capability registry and published from the public repository [github.com/96astro/astro96-go](https://github.com/96astro/astro96-go) as tag `v0.3.11` (942 capabilities). Release steps: [RELEASING.md](RELEASING.md).

## Install

```sh
go get github.com/96astro/astro96-go@v0.3.11
```

```go
import astro96 "github.com/96astro/astro96-go"
```

The package name is `astro96`; the alias keeps the import readable, as the module path ends in `sdk-go`.

**Full reference:** https://96astroapi.com/docs/reference

## Use

```go
client, err := astro96.NewClient(os.Getenv("ASTRO_API_KEY"))
answer, err := client.PlanetPositions(ctx, map[string]any{
    "datetime":  "1990-10-18T14:30:00",
    "timezone":  "Asia/Kolkata",
    "latitude":  28.6139,
    "longitude": 77.209,
})
fmt.Println(string(answer)) // the response JSON: data, meta
```

A request may be a struct, a map, a JSON string or `[]byte`. The answer is a `json.RawMessage`, so you decode it into your own types. PDF and MP3 reports use `CreatePdfJob`, `CreateAudioJob` and `GetJob`. Any capability can also be called by name with `Call(ctx, family, id, request)`.

There is one method for each capability in the [API reference](https://96astroapi.com/docs/reference), named from its id (`planet-positions` is `PlanetPositions`).

## Name your app (optional)

Optional: tell the API which app is calling, so you can see where your keys are used (the dashboard's *Where your keys are used*) and spot a leaked key. 

```go
client, err := astro96.NewClient(key, astro96.WithAppInfo("Acme Shop", "2.1.0", "https://shop.acme.com"))
```

The name is required (printable ASCII, at most 60 characters, no `/` or parentheses); the version (at most 40) and the url (`http(s)`, at most 120) are optional. It is sent as the `X-Astro-App` header, never with your key; the API keeps the name, the version and only the **host** of the url. The User-Agent also carries the platform (`plt/node`, `plt/linux`...). An invalid value is refused when the client is created. (`NewClient` returns the error)

## Errors and retries

An error answer is an `*astro96.Error` with the HTTP `Status` and the API's `Code`; use `errors.As` to read it. Calls that fail with a retryable error are retried (3 times by default, with backoff) using the same idempotency key, so they are never charged twice.

## Keys

Keep your secret key on your server, and never ship it in an app or a browser.

## Regenerating

`python tools/sdk/generate_go.py` rewrites this folder from the registry. The files marked "DO NOT EDIT" are overwritten. `RELEASING.md` is written by the same script.

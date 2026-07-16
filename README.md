# Go REST API Labs — 25 Real-World Projects

### Learning REST by building tools you'd actually use

---

## How to Use This Document

These 25 labs teach REST API programming in Go the way it's actually done in a real job. You will spend the first half **consuming** APIs (calling other people's servers), and the second half **building** your own REST servers. Both skills matter — real backend engineers do both every day.

Every lab is built around a **real, free API** — no fake data, no toy endpoints. When your tool works, it produces genuinely useful output: real weather, real currency rates, real earthquakes.

### The rules (same as your other labs)

1. **Scaffold, not solutions.** Most labs give you structure and hints, not finished code. You fill in the logic. That struggle is the learning.
2. **Read the JSON before you code.** Always open the API URL in your browser first and *look* at the shape of the response. You cannot decode JSON you haven't seen.
3. **One repo per lab** (or per tier — your choice). Commit as you go.
4. **Test what you can.** Not every lab needs tests, but the ones marked 🧪 do. You'll learn `httptest` — the standard way to test HTTP code without hitting the real network.

### Difficulty tiers

| Tier | Labs | Focus |
|---|---|---|
| **1 — Fundamentals** | 1–6 | GET requests, JSON decoding, query params, error handling |
| **2 — Robust clients** | 7–14 | Reusable clients, headers, auth, pagination, retries, caching, concurrency |
| **3 — Mashup tools** | 15–19 | Combining multiple APIs into one useful tool |
| **4 — Building servers** | 20–25 | Writing your own REST APIs with `net/http` |

Do them in order. Each tier builds on the last. By Lab 25 you'll have built a complete REST service — which is exactly what the Markhaur project needs.

---

## The One Pattern You'll Use Everywhere

Before Lab 1, understand this. **Every** API call in Go follows the same five steps:

```go
// 1. Build the URL
url := "https://api.example.com/thing?id=42"

// 2. Make the request
resp, err := http.Get(url)
if err != nil {
    return fmt.Errorf("request failed: %w", err)
}
defer resp.Body.Close() // ALWAYS close the body

// 3. Check the status code
if resp.StatusCode != http.StatusOK {
    return fmt.Errorf("unexpected status: %s", resp.Status)
}

// 4. Decode the JSON into a struct
var result MyStruct
if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
    return fmt.Errorf("decode failed: %w", err)
}

// 5. Use the data
fmt.Println(result.SomeField)
```

Four things beginners get wrong here, every time:
- **Forgetting `defer resp.Body.Close()`** — leaks connections. Do it immediately after checking `err`.
- **Not checking `StatusCode`** — a 404 or 500 still gives you a `resp`, but the body isn't what you expect.
- **Struct field tags** — your Go field is `Temp float64` but the JSON key is `"temperature_2m"`. You need `` `json:"temperature_2m"` `` or the field stays empty (zero value) with no error.
- **Exported fields** — JSON decoding only fills **capitalized** (exported) struct fields. A lowercase field is invisible to `encoding/json`.

Keep this section open. You'll refer back to it constantly.

---
---

# TIER 1 — Fundamentals

Small, focused CLI tools. One API each. Master the five-step pattern.

---

## Lab 1 — `weathernow`: Current Weather by Coordinates

**The exemplar.** This lab has the most hand-holding. Later labs give you less.

### Scenario
Build a CLI that takes a latitude and longitude and prints the current weather.

### REST concepts
GET requests, query parameters, decoding nested JSON, struct tags.

### The API — Open-Meteo (no key, no signup)
```
https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41&current=temperature_2m,wind_speed_10m,weather_code
```

**Open this URL in your browser first.** You'll see something like:
```json
{
  "latitude": 52.52,
  "longitude": 13.419998,
  "current_units": { "temperature_2m": "°C", "wind_speed_10m": "km/h" },
  "current": {
    "time": "2026-07-16T14:00",
    "temperature_2m": 24.3,
    "wind_speed_10m": 11.2,
    "weather_code": 3
  }
}
```

### Your tasks
```bash
$ weathernow -lat 52.52 -lon 13.41
Weather at 52.52, 13.41
  Temperature: 24.3°C
  Wind:        11.2 km/h
  Conditions:  Overcast
```

### Scaffold — `main.go`
```go
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
)

type forecastResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WindSpeed   float64 `json:"wind_speed_10m"`
		WeatherCode int     `json:"weather_code"`
	} `json:"current"`
}

func main() {
	lat := flag.Float64("lat", 0, "latitude")
	lon := flag.Float64("lon", 0, "longitude")
	flag.Parse()

	if err := run(*lat, *lon); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(lat, lon float64) error {
	// TODO: build the URL. Use fmt.Sprintf with the lat/lon values.
	//       request current=temperature_2m,wind_speed_10m,weather_code
	// TODO: follow the five-step pattern to fetch and decode into forecastResponse
	// TODO: print the result. Convert weather_code to text with weatherText().
	return nil
}

// weatherText maps a WMO weather code to a human description.
// Full table: https://open-meteo.com/en/docs (search "WMO Weather interpretation codes")
func weatherText(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1, 2, 3:
		return "Partly cloudy to overcast"
	case 45, 48:
		return "Fog"
	case 51, 53, 55:
		return "Drizzle"
	case 61, 63, 65:
		return "Rain"
	case 71, 73, 75:
		return "Snow"
	case 80, 81, 82:
		return "Rain showers"
	case 95, 96, 99:
		return "Thunderstorm"
	default:
		return fmt.Sprintf("Unknown (code %d)", code)
	}
}
```

### Hint for building the URL safely
Don't paste values into a string by hand for anything user-facing — use `net/url`:
```go
base, _ := url.Parse("https://api.open-meteo.com/v1/forecast")
q := base.Query()
q.Set("latitude", fmt.Sprintf("%f", lat))
q.Set("longitude", fmt.Sprintf("%f", lon))
q.Set("current", "temperature_2m,wind_speed_10m,weather_code")
base.RawQuery = q.Encode()
finalURL := base.String()
```
This handles escaping automatically. You'll use `url.Values` in almost every lab.

### Stretch
- Add a `-daily` flag that also shows today's high/low (`daily=temperature_2m_max,temperature_2m_min`).
- Color the temperature: blue below 10°C, green 10–25, red above 25 (reuse the ANSI codes from `gls`).

---

## Lab 2 — `weather`: Weather by City Name

### Scenario
Nobody remembers coordinates. Take a **place name** and print its weather. This means **two API calls chained together**: name → coordinates → weather.

### REST concepts
Chaining requests, using the output of one call as input to the next, handling "no results".

### The APIs (both Open-Meteo, no key)
Geocoding:
```
https://geocoding-api.open-meteo.com/v1/search?name=Lahore&count=1
```
Returns:
```json
{
  "results": [
    { "name": "Lahore", "latitude": 31.558, "longitude": 74.3507, "country": "Pakistan", "admin1": "Punjab" }
  ]
}
```
Then feed the lat/lon into the forecast API from Lab 1.

### Your tasks
```bash
$ weather Lahore
Lahore, Punjab, Pakistan (31.56, 74.35)
  Temperature: 38.1°C
  Conditions:  Clear sky

$ weather "New York"
New York, New York, United States (40.71, -74.01)
  ...

$ weather Xyzabc
error: no location found for "Xyzabc"
```

### Design hints
- Split into two functions: `geocode(name string) (location, error)` and `fetchWeather(lat, lon float64) (weather, error)`.
- If the `results` array is empty or missing, return a clear "no location found" error — **don't panic on an empty slice**.
- The place name comes from `flag.Args()`, not a flag. Join multiple args with a space so `weather New York` works without quotes too.

### Stretch
- If the geocoder returns multiple matches, show them numbered and let the user pick.
- Cache geocoding results to a local JSON file so repeated lookups of the same city skip the first call (previews Lab 11).

---

## Lab 3 — `countryfacts`: Country Information CLI

### Scenario
Look up any country and print its capital, population, region, languages, currencies, and flag.

### REST concepts
Deeply nested JSON, decoding into maps, `?fields=` to trim responses, handling arrays.

### The API — REST Countries (no key)
```
https://restcountries.com/v3.1/name/pakistan?fields=name,capital,population,region,languages,currencies,flags
```
> Note: the `/all` endpoint now **requires** a `?fields=` parameter or it returns an error. Always request only the fields you need.

Sample (trimmed):
```json
[
  {
    "name": { "common": "Pakistan", "official": "Islamic Republic of Pakistan" },
    "capital": ["Islamabad"],
    "population": 220892331,
    "region": "Asia",
    "languages": { "eng": "English", "urd": "Urdu" },
    "currencies": { "PKR": { "name": "Pakistani rupee", "symbol": "₨" } }
  }
]
```

### Your tasks
```bash
$ countryfacts Pakistan
Pakistan (Islamic Republic of Pakistan)
  Capital:     Islamabad
  Region:      Asia
  Population:  220,892,331
  Languages:   English, Urdu
  Currencies:  Pakistani rupee (₨)
```

### The tricky parts (this is why it's Lab 3, not Lab 1)
- The response is a **JSON array**, even for one country. Decode into `[]country`, then use `[0]`.
- `languages` and `currencies` are **objects with unknown keys**. Decode them as `map[string]string` and `map[string]struct{...}`. You can't know the keys ahead of time, so you can't use named struct fields.
- Format the population with thousands separators. Write a small helper, or use `golang.org/x/text/message` (look it up).

### Stretch
- Add `-flag` to print the flag URL, or even render it in the terminal if you're feeling ambitious.
- Add a `border` mode: given a country, list its neighbors (the `borders` field gives country codes — resolve them via `/alpha/{code}`).

---

## Lab 4 — `fx`: Currency Converter

### Scenario
Convert an amount from one currency to another using live central-bank rates.

### REST concepts
Query parameters that change results, doing arithmetic on decoded values, formatting money.

### The API — Frankfurter (no key)
```
https://api.frankfurter.dev/v1/latest?base=USD&symbols=EUR,GBP,PKR
```
Returns:
```json
{
  "amount": 1.0,
  "base": "USD",
  "date": "2026-07-15",
  "rates": { "EUR": 0.92, "GBP": 0.79, "PKR": 278.5 }
}
```
> Check the current docs at https://frankfurter.dev — the base host is `api.frankfurter.dev`.

### Your tasks
```bash
$ fx 100 USD PKR
100.00 USD = 27,850.00 PKR  (rate 278.5000, as of 2026-07-15)

$ fx 50 EUR USD
50.00 EUR = 54.35 USD  (rate 1.0870, as of 2026-07-15)
```

### Design hints
- Parse three positional args: amount (float), from (string), to (string). Validate the amount parses and currencies are 3 letters.
- `rates` is a `map[string]float64`. Pull out the target currency; error clearly if it's missing (unknown currency code).
- Uppercase the currency codes before sending — the API expects `USD`, not `usd`.

### Stretch
- Add a `-table` mode: given a base currency, print rates for the 10 most common currencies.
- Add historical mode: `fx 100 USD EUR --date 2020-01-02` (the API supports a date in the path).

---

## Lab 5 — `define`: Dictionary Lookup 🧪

### Scenario
Look up a word and print its pronunciation, part of speech, and definitions.

### REST concepts
Handling `404` gracefully (word not found), decoding arrays of arrays of objects, your first `httptest` test.

### The API — Free Dictionary API (no key)
```
https://api.dictionaryapi.dev/api/v2/entries/en/serendipity
```
The response is **heavily nested** — an array of entries, each with an array of `meanings`, each with an array of `definitions`. Open it in your browser and study it before writing structs.

A **missing word returns HTTP 404** with a different JSON shape (an error object, not an array). Your code must handle this.

### Your tasks
```bash
$ define serendipity
serendipity  /ˌsɛɹənˈdɪpɪti/
  noun
    1. A combination of events which have come together by chance to make a surprisingly good outcome.

$ define asdfgh
"asdfgh" not found in the dictionary
```

### The testing part 🧪
This is your first `httptest` lab. You'll test your parsing **without hitting the real API**:
```go
func TestParseDefinition(t *testing.T) {
	// A trimmed real response saved as a string constant, or in testdata/serendipity.json
	body := `[{"word":"serendipity","phonetics":[{"text":"/.../"}], ...}]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	// Point your client at server.URL instead of the real API
	entry, err := lookup(server.Client(), server.URL, "serendipity")
	// assert entry.Word == "serendipity", etc.
}
```
Key idea: **make your `lookup` function take the base URL and an `*http.Client` as parameters.** That's what makes it testable. Hardcoded URLs cannot be tested. Remember this — it's the single most important testing lesson in this document.

### Stretch
- Save a real 404 response in `testdata/notfound.json` and add a test that your code returns the "not found" error for it.

---

## Lab 6 — `myip`: Public IP + Geolocation

### Scenario
Print your own public IP address and where the internet thinks you are.

### REST concepts
APIs that return a `status` field you must check (not just HTTP status), optional path parameters.

### The API — ip-api.com (no key, HTTP only on free tier)
```
http://ip-api.com/json/          → info about YOUR ip
http://ip-api.com/json/8.8.8.8   → info about a specific ip
```
Returns:
```json
{
  "status": "success",
  "country": "Pakistan",
  "regionName": "Punjab",
  "city": "Lahore",
  "isp": "PTCL",
  "query": "203.0.113.5"
}
```

### Your tasks
```bash
$ myip
IP:       203.0.113.5
Location: Lahore, Punjab, Pakistan
ISP:      PTCL

$ myip 8.8.8.8
IP:       8.8.8.8
Location: Ashburn, Virginia, United States
ISP:      Google LLC
```

### The lesson here
Some APIs return HTTP 200 even on failure, putting the real result in a `"status"` field. Check **both**: the HTTP status code *and* the body's `status == "success"`. If status is `"fail"`, the response has a `"message"` field explaining why — surface it.

### Stretch
- Add `-json` to print the raw response prettily (`json.MarshalIndent`).
- Combine with Lab 2: after finding your city, show its current weather.

---
---

# TIER 2 — Robust Real-World Clients

Real APIs rate-limit you, require headers, paginate, and occasionally fail. This tier teaches you to handle all of it. **Start by building a reusable client — you'll use it for the rest of the tier.**

---

## Lab 7 — `apiclient`: A Reusable HTTP Client Package 🧪

### Scenario
Stop repeating the five-step pattern in every tool. Build a small package that wraps it once, correctly.

### REST concepts
`http.Client` configuration, timeouts, custom `User-Agent`, typed errors, generics (optional but nice).

### What to build
A package `httpx` with:
```go
package httpx

type Client struct {
	base    string
	http    *http.Client
	userAgent string
}

func New(base string, opts ...Option) *Client { ... }

// GetJSON fetches path (joined to base), decodes JSON into out.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error { ... }
```

### Requirements
- **Always set a timeout.** `http.DefaultClient` has *no timeout* — a hung server hangs your program forever. Use `&http.Client{Timeout: 10 * time.Second}`.
- **Always set a `User-Agent`.** Many APIs (GitHub, Nominatim) reject requests without one. Make it configurable, default to something like `"go-rest-labs/1.0"`.
- **Take a `context.Context`** on every call, so callers can cancel/timeout. Use `http.NewRequestWithContext`.
- **Return a typed error** for non-2xx responses so callers can inspect the status:
  ```go
  type APIError struct {
      StatusCode int
      Status     string
      Body       string
  }
  func (e *APIError) Error() string { ... }
  ```
- Use the **functional options pattern** (`opts ...Option`) for configuration — this is idiomatic Go and you'll see it everywhere at work.

### Testing 🧪
Test against `httptest.NewServer`:
- a handler that returns 200 + valid JSON → decodes correctly
- a handler that returns 500 → returns an `*APIError` with `StatusCode == 500`
- a handler that sleeps 2s with a 100ms client timeout → returns a timeout error

### Why this matters
From Lab 8 onward you'll build tools *on top of* this client. This is exactly how real Go services are structured: a shared client layer, then feature code on top. Get it right and the rest of the tier is easy.

---

## Lab 8 — `ghcard`: GitHub User Card

### Scenario
Print a summary card for any GitHub user.

### REST concepts
Required headers (`User-Agent`, `Accept`), reading rate-limit headers, using your `httpx` client from Lab 7.

### The API — GitHub REST API (no key needed for public data)
```
https://api.github.com/users/torvalds
```
> GitHub **requires** a `User-Agent` header — requests without one get 403. This is why Lab 7 made it configurable.

### Your tasks
```bash
$ ghcard torvalds
Linus Torvalds (@torvalds)
  Bio:       (none)
  Company:   Linux Foundation
  Followers: 210,431   Following: 0
  Public repos: 8
  Rate limit: 58/60 remaining, resets in 42m
```

### The lesson
Every GitHub response includes headers:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 58
X-RateLimit-Reset: 1752680400   (Unix timestamp)
```
Unauthenticated, you get **60 requests/hour**. Read these headers and show the user how many they have left. Parse `X-RateLimit-Reset` (Unix seconds) into a "resets in Nm" string with `time.Unix()` and `time.Until()`.

To read headers you'll need access to the `http.Response`, so add a method to `httpx` that returns the response (or the headers) alongside the decoded body.

### Stretch
- Support a `GITHUB_TOKEN` env var. With a token in the `Authorization: Bearer <token>` header, your limit jumps to 5,000/hour. This previews Lab 13 (auth).

---

## Lab 9 — `ghrepos`: List All Repos (Pagination)

### Scenario
List **every** public repo for a user or org — not just the first 30.

### REST concepts
Pagination. This is a top-5 real-world REST skill and almost every beginner gets it wrong.

### The API
```
https://api.github.com/users/golang/repos?per_page=100&page=1
```
GitHub returns at most 100 items per page. To get them all you must loop, incrementing `page`, until you get an empty page (or follow the `Link` header).

### Your tasks
```bash
$ ghrepos golang
Fetching repos for golang...
  page 1: 100 repos
  page 2: 47 repos
Total: 147 repos

Top 5 by stars:
  go          125,000 ★
  tools        7,800 ★
  ...
```

### Two ways to paginate — do the first, understand the second
1. **Page counter (simpler):** loop `page = 1, 2, 3...`, stop when a page returns fewer than `per_page` items.
2. **`Link` header (what big clients do):** the response has a header like
   `Link: <...&page=2>; rel="next", <...&page=5>; rel="last"`. Parse it and follow `rel="next"` until it's gone. Try this as a stretch — parsing the Link header is a genuinely useful skill.

### Watch out
- Don't loop forever. Cap at a sane max (say 20 pages) as a safety net.
- Respect the rate limit from Lab 8 — 60/hour unauthenticated means a big org can exhaust your limit. Print a friendly message if you hit a 403 with `X-RateLimit-Remaining: 0`.

---

## Lab 10 — `retry`: Resilient Requests with Backoff 🧪

### Scenario
Networks fail. Servers return 500s and 429s. Make your client retry intelligently.

### REST concepts
Exponential backoff, jitter, honoring `Retry-After`, distinguishing retryable vs permanent errors.

### What to build
Add a `GetJSONWithRetry` to your `httpx` package (or a wrapper):
- Retry on: connection errors, HTTP 429 (too many requests), and 5xx (server errors).
- **Never** retry on 4xx except 429 — a 404 won't fix itself.
- Backoff: wait `base * 2^attempt` between tries (e.g. 200ms, 400ms, 800ms...), plus a small random **jitter** so many clients don't retry in lockstep.
- If a `429` or `503` response includes a `Retry-After` header, wait *that* long instead.
- Cap at N attempts (e.g. 4), then return the last error.
- Respect `context` cancellation *during* the wait — use `select` on `ctx.Done()` and a `time.After`, not a bare `time.Sleep`.

### Testing 🧪 (this is the fun part)
Use `httptest` with a handler that **fails the first 2 times, then succeeds**:
```go
var calls int32
server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	n := atomic.AddInt32(&calls, 1)
	if n < 3 {
		w.WriteHeader(http.StatusServiceUnavailable) // 503
		return
	}
	fmt.Fprint(w, `{"ok":true}`)
}))
```
Assert your client eventually succeeds and made exactly 3 calls. Then test a handler that always returns 500 and assert it gives up after N attempts. Then test that a 404 is **not** retried (calls == 1).

### Why this matters
This is the difference between a script and production code. Careem's services do exactly this on every internal call.

---

## Lab 11 — `geocache`: A Caching Layer 🧪

### Scenario
Re-fetching the same data wastes time and burns rate limits. Add a cache. (Bonus: Nominatim's usage policy *requires* clients to cache results — so this is a real rule, not just an optimization.)

### REST concepts
Response caching, TTL/expiry, cache keys, the trade-off between freshness and cost.

### What to build
A geocoding CLI (place name → coordinates, using Open-Meteo's geocoding API from Lab 2) with a **two-level cache**:
1. **In-memory** map for the current run.
2. **On-disk** JSON file (e.g. `~/.geocache.json`) that survives restarts, with a TTL per entry (e.g. 7 days).

```go
type cacheEntry struct {
	Location  location  `json:"location"`
	FetchedAt time.Time `json:"fetched_at"`
}
// key: the lowercased place name
```

### Your tasks
```bash
$ geocache Lahore
Lahore → 31.5580, 74.3507  (fetched from API)

$ geocache Lahore
Lahore → 31.5580, 74.3507  (from cache)

$ geocache Lahore --no-cache
Lahore → 31.5580, 74.3507  (fetched from API)
```

### Design hints
- On startup, load the disk cache (ignore errors — a missing file just means empty cache).
- On lookup: check memory → check disk (and validate TTL) → fall back to the API, then write back to both.
- On shutdown (or after each write), persist the map to disk. Watch for concurrent writes if you add goroutines later — a `sync.Mutex` around the map.

### Testing 🧪
- Populate the cache, then point the API at an `httptest` server that **panics if called**. Assert a cached lookup never triggers the server (proves the cache works).
- Add an expired entry (FetchedAt far in the past) and assert it *does* refetch.

---

## Lab 12 — `hn`: Concurrent Hacker News Reader

### Scenario
Fetch and display the current top 30 Hacker News stories with title, score, and URL. The catch: the API only gives you **story IDs** in one call — you must fetch each story's details **individually**. Doing that sequentially is painfully slow (30 round-trips). Do it **concurrently**.

### REST concepts
Concurrent requests, worker pools / `errgroup`, `context` cancellation, preserving order.

### The API — Hacker News (Firebase, no key)
```
https://hacker-news.firebaseio.com/v0/topstories.json        → [39234, 39235, ...]  (500 IDs)
https://hacker-news.firebaseio.com/v0/item/39234.json        → { "title": "...", "score": 120, "url": "...", "by": "..." }
```

### Your tasks
```bash
$ hn
Top Hacker News stories:
  1. [412★] Show HN: I built a thing        https://...
  2. [389★] Rust vs Go in 2026              https://...
  ...
 30. [ 88★] Ask HN: Best keyboards          https://news.ycombinator.com/item?id=...
Fetched 30 stories in 0.4s (concurrent)
```

### The concurrency requirement
- Take the first 30 IDs from `topstories.json`.
- Fetch all 30 items **in parallel**, but **bounded** — don't fire 30 requests at once with no limit. Use a worker pool (channel of jobs + fixed number of goroutines) OR `golang.org/x/sync/errgroup` with `SetLimit(8)`.
- **Preserve order** — the output must be ranked 1–30 even though responses arrive out of order. Store results in a slice indexed by position, not by append.
- If any fetch fails, the whole thing shouldn't crash — either skip that story or cancel the rest via context, your choice (document which and why).

### Prove it's concurrent
Time it. A sequential version takes ~3–5s; a concurrent one with 8 workers should be under 1s. Print the elapsed time. Try `-workers 1` vs `-workers 8` and watch the difference.

### Stretch
- Add `-n 50` to control how many stories.
- Add a simple TUI or just clickable links; or pipe to `less`.

---

## Lab 13 — `apod`: NASA Picture of the Day (API Keys)

### Scenario
Fetch NASA's Astronomy Picture of the Day. This API needs an **API key** — your first authenticated API.

### REST concepts
API key authentication (query param style), configuration via environment variables, the `DEMO_KEY` pattern.

### The API — NASA APOD
```
https://api.nasa.gov/planetary/apod?api_key=DEMO_KEY
```
`DEMO_KEY` works out of the box (heavily rate-limited). Get a free real key in 30 seconds at https://api.nasa.gov and it just works better.

### Your tasks
```bash
$ export NASA_API_KEY=your_key_here
$ apod
Astronomy Picture of the Day — 2026-07-16
  Title: The Whirlpool Galaxy
  Type:  image
  URL:   https://apod.nasa.gov/apod/image/...
  
  Explanation: ...
```

### The lesson — never hardcode secrets
- Read the key from the `NASA_API_KEY` environment variable (`os.Getenv`).
- Fall back to `DEMO_KEY` if unset, and print a hint that the user should set their own.
- **Never** commit an API key to git. Add a note in your README about the env var. This habit matters enormously — leaked keys are one of the most common real-world security incidents.

### Two ways keys travel
This API puts the key in a **query parameter**. Many others use a **header** (`Authorization: Bearer ...` or `X-API-Key: ...`). Add a comment in your code noting which style APOD uses, and how you'd switch to the header style. You'll use the header style in Lab 24.

### Stretch
- Add `-date 2020-07-04` to fetch a specific day's picture.
- Add `-download` to save the image to disk (fetch the image URL, stream `resp.Body` to a file with `io.Copy`).

---

## Lab 14 — `multiweather`: Rate-Limited Batch Fetching

### Scenario
Fetch current weather for a **list of cities** (from a file or args), but be a polite API citizen: never exceed N requests per second.

### REST concepts
Client-side rate limiting, `time.Ticker` / token bucket, combining rate limiting *with* concurrency.

### Your tasks
```bash
$ multiweather cities.txt --rate 5
Fetching weather for 20 cities (max 5 req/sec)...
  Lahore       38.1°C  Clear
  Karachi      33.0°C  Cloudy
  Islamabad    31.4°C  Rain
  ...
Done in 4.1s
```

### The core technique
A **rate limiter** paces your requests. The simplest correct version in Go:
```go
limiter := time.NewTicker(time.Second / time.Duration(rate)) // e.g. 5/sec → every 200ms
defer limiter.Stop()

for _, city := range cities {
	<-limiter.C          // block until the ticker allows the next request
	go fetchWeather(city) // (with a WaitGroup, and bounded concurrency)
}
```
For a more robust version, look at `golang.org/x/time/rate` — the standard library-adjacent token-bucket limiter. Implement the `time.Ticker` version first to understand it, then optionally swap in `rate.Limiter`.

### The challenge
You need to **combine** rate limiting (don't exceed 5/sec) with concurrency (don't wait for each to finish before starting the next) and ordered output. This is genuinely tricky — take your time. Chain the geocoding from Lab 2 in too, and it's a real tool.

### Stretch
- Read cities from stdin so you can `cat cities.txt | multiweather`.
- Output as a formatted table with `text/tabwriter`.

---
---

# TIER 3 — Mashup Tools

Combining several APIs into one genuinely useful thing. This is what a lot of real backend work actually is: gluing services together.

---

## Lab 15 — `briefing`: City Travel Briefing

### Scenario
One command, one city name, a complete briefing: where it is, current weather, the country's basic facts, its currency, and the local time. This combines **four APIs** you've already used.

### REST concepts
Orchestrating multiple APIs, running independent calls concurrently, graceful degradation (if one API fails, still show the rest).

### APIs to combine
1. Open-Meteo geocoding → coordinates + country (Lab 2)
2. Open-Meteo forecast → weather (Lab 1)
3. REST Countries → capital, currency, languages (Lab 3)
4. A time API (e.g. `https://timeapi.io/api/Time/current/coordinate?latitude=..&longitude=..`) → local time

### Your tasks
```bash
$ briefing Istanbul
━━━ Istanbul, Turkey ━━━
  Coordinates:  41.01, 28.96
  Local time:   2026-07-16 17:34
  Weather:      29°C, Clear sky, wind 14 km/h
  Country:      Turkey — capital Ankara, pop. 84,339,067
  Currency:     Turkish lira (₺)
  Languages:    Turkish
```

### Design requirements
- After geocoding (which must happen first — everything needs the coordinates), fire the **weather, country, and time** calls **concurrently** with `errgroup` — they're independent.
- **Graceful degradation:** if the time API is down, still print everything else with `Local time: unavailable`. A briefing that fails entirely because one of four services hiccuped is a bad briefing. Collect per-section errors instead of failing the whole command.
- Reuse your `httpx` client (Lab 7) and its retry (Lab 10) for every call.

### Why this is a great portfolio piece
This is a real "backend aggregator" — the exact shape of a microservice that composes other services. Mention concurrency + graceful degradation when you demo it in an interview.

---

## Lab 16 — `quake`: Earthquake Monitor

### Scenario
Show recent significant earthquakes worldwide, filterable by magnitude and region.

### REST concepts
Parsing **GeoJSON** (a nested standard format), filtering result sets, time-window query params.

### The API — USGS Earthquakes (no key)
```
https://earthquake.usgs.gov/fdsnws/event/1/query?format=geojson&starttime=2026-07-09&minmagnitude=4.5
```
GeoJSON structure:
```json
{
  "features": [
    {
      "properties": { "mag": 5.2, "place": "120km S of Tokyo", "time": 1752600000000, "url": "..." },
      "geometry": { "coordinates": [140.5, 35.1, 10.0] }
    }
  ]
}
```
Note: `time` is **Unix milliseconds**; `coordinates` are `[longitude, latitude, depth_km]` (lon first!).

### Your tasks
```bash
$ quake --min-mag 5.0 --days 7
Significant earthquakes (mag ≥ 5.0, last 7 days):
  M5.8  2026-07-14 03:12  95km E of Some Place       depth 12km
  M5.2  2026-07-13 22:40  120km S of Tokyo, Japan    depth 10km
  ...
23 events found.
```

### Design hints
- Build the `starttime` from `time.Now().AddDate(0, 0, -days)` formatted as `2006-01-02`.
- Convert `time` (ms) with `time.UnixMilli(v)`.
- Sort by magnitude descending, or by time — offer a `-sort` flag.
- Watch the coordinate order: `[lon, lat, depth]`. Getting lat/lon swapped is a classic bug.

### Stretch
- Add `--near "35.6,139.7" --radius 500` and filter to quakes within 500km using the haversine formula.
- Turn it into a monitor: poll every 5 minutes and print only *new* events (previews scheduled tasks / long-running services).

---

## Lab 17 — `crypto`: Portfolio Tracker 🧪

### Scenario
Read your crypto holdings from a file, fetch live prices, and show total portfolio value with per-coin breakdown.

### REST concepts
Batch requests (many IDs in one call), reading local config, computing over API data, concurrency-vs-batching trade-off.

### The API — CoinGecko (no key, free tier, rate-limited)
```
https://api.coingecko.com/api/v3/simple/price?ids=bitcoin,ethereum,solana&vs_currencies=usd
```
Returns:
```json
{ "bitcoin": {"usd": 61250}, "ethereum": {"usd": 3400}, "solana": {"usd": 145} }
```

### Input — `portfolio.json`
```json
[
  { "id": "bitcoin", "amount": 0.5 },
  { "id": "ethereum", "amount": 4 },
  { "id": "solana", "amount": 20 }
]
```

### Your tasks
```bash
$ crypto portfolio.json
Coin        Amount      Price       Value
bitcoin     0.5000      $61,250     $30,625.00
ethereum    4.0000      $3,400      $13,600.00
solana      20.0000     $145        $2,900.00
─────────────────────────────────────────────
Total portfolio value:              $47,125.00
```

### Design decision to make (and document)
CoinGecko lets you request **all prices in one call** (comma-separated `ids`). That's better than one call per coin. Build the comma-separated `ids` list from the portfolio, fetch once, then join with your holdings. This teaches an important lesson: **batch when the API allows it** — it's faster and kinder than concurrency.

### Testing 🧪
- Save a sample price response in `testdata/prices.json`, serve it with `httptest`, and assert your total is computed correctly. Pure logic (holdings × price = value) is easy to test and easy to get wrong with floats — test it.

### Stretch
- Add `--vs eur` to price in other currencies.
- Sort holdings by value descending. Show each coin's % of the portfolio.

---

## Lab 18 — `books`: Book Finder

### Scenario
Search for books by title/author, then drill into one to see editions, publish year, and subjects.

### REST concepts
Search endpoints, following links between resources (search result → work → editions), ISBN lookups.

### The API — Open Library (no key)
```
https://openlibrary.org/search.json?q=the+go+programming+language
https://openlibrary.org/isbn/9780134190440.json
```

### Your tasks
```bash
$ books search "go programming language"
Results:
  1. The Go Programming Language — Donovan & Kernighan (2015)
  2. ...

$ books isbn 9780134190440
The Go Programming Language
  Authors:   Alan A. A. Donovan, Brian W. Kernighan
  Published: 2015, Addison-Wesley
  Pages:     380
  Subjects:  Go (Computer program language), Programming
```

### Design hints
- Two subcommands: `search <query>` and `isbn <number>`. Dispatch on `os.Args[1]`. (You'll do this "properly" with cobra in the gtodo project — here, do it by hand to appreciate why cobra exists.)
- The search response's `docs` array has `title`, `author_name` (a slice), `first_publish_year`, and `key` (a link to the work). Handle missing fields — not every book has every field.
- ISBN lookup returns a different shape. Author info there is a list of `{"key": "/authors/OL..."}` — following those requires another call. Do it as a stretch.

### Stretch
- Resolve author keys to names (`https://openlibrary.org/authors/OL...json`) concurrently.
- Add `books cover 9780134190440` to download the cover image (`https://covers.openlibrary.org/b/isbn/{isbn}-L.jpg`).

---

## Lab 19 — `quiz`: Terminal Trivia Game

### Scenario
A playable trivia game in the terminal. Fetch questions, shuffle answers, score the player. Teaches **stateful API sessions**.

### REST concepts
Session tokens (to avoid repeat questions), base64 decoding of API fields, interactive stdin loops, enum-like category params.

### The API — Open Trivia DB (no key)
```
https://opentdb.com/api_token.php?command=request         → get a session token
https://opentdb.com/api.php?amount=10&type=multiple&token=YOUR_TOKEN&encode=base64
```
Use `encode=base64` and **decode each field** — this forces you to learn `encoding/base64` and handle the fact that API data often needs post-processing. The session **token** ensures you don't get the same question twice until you exhaust the pool.

### Your tasks
```bash
$ quiz --amount 5 --category 18
Category: Science: Computers
Q1: What does CPU stand for?
  1) Central Process Unit
  2) Central Processing Unit
  3) Computer Personal Unit
  4) Central Processor Unit
Your answer: 2
✓ Correct!

...

Final score: 4/5 (80%)
```

### Design requirements
- Request a token once at startup, reuse it for all questions.
- Each question comes with one `correct_answer` and several `incorrect_answers`. **Shuffle** them together (`math/rand`) so the correct one isn't always first, but remember which is right.
- Read the player's numbered answer from stdin (`bufio.Scanner`). Validate input.
- HTML entities may appear in questions (e.g. `&quot;`). Decode with `html.UnescapeString` — another "API data needs cleaning" lesson. (Or rely on base64 mode, which sidesteps entities — try both and see the difference.)

### Stretch
- Track a high score in a local file (reuse the persistence idea from Lab 11).
- Add difficulty and category selection menus (fetch categories from `https://opentdb.com/api_category.php`).

---
---

# TIER 4 — Building Your Own REST APIs

Until now you've been a **client**. Now you become the **server**. This is where you learn what's actually happening on the other side of every request you've made — and it's exactly what the Markhaur project requires. Everything here uses the standard library `net/http`; no frameworks yet.

> **Go version note:** these labs use the improved routing patterns added in **Go 1.22** (e.g. `mux.HandleFunc("GET /tasks/{id}", ...)`). Confirm `go version` shows 1.22+. If you're on 1.21, you'll route manually — doable but more code.

---

## Lab 20 — `firstserver`: Your First REST Server 🧪

### Scenario
A server with a few read-only endpoints. Learn the request→handler→response cycle from the *inside*.

### REST concepts
`http.ServeMux`, handlers, writing JSON responses, setting status codes and `Content-Type`, HTTP methods.

### Endpoints
```
GET /health           → {"status":"ok"}
GET /time             → {"time":"2026-07-16T17:34:00Z","unix":1752680040}
GET /echo?msg=hello   → {"echo":"hello"}
```

### Scaffold
```go
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /time", handleTime)
	mux.HandleFunc("GET /echo", handleEcho)

	slog.Info("listening", "addr", ":8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("server failed", "err", err)
	}
}

// writeJSON is a helper you'll reuse in every server lab. Build it well.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	// TODO: writeJSON(w, 200, map or struct with status:"ok")
}

func handleTime(w http.ResponseWriter, r *http.Request) {
	// TODO: return current time (RFC3339) and unix seconds
}

func handleEcho(w http.ResponseWriter, r *http.Request) {
	// TODO: read r.URL.Query().Get("msg"); if empty, return 400 with an error message
	// TODO: otherwise echo it back
}
```

### Test it
```bash
go run .
# in another terminal:
curl localhost:8080/health
curl "localhost:8080/echo?msg=hello"
curl -i localhost:8080/time   # -i shows headers — verify Content-Type is application/json
```

### Testing 🧪 — meet `httptest.NewRecorder`
You can test handlers **without starting a server**:
```go
func TestHealth(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	handleHealth(rec, req)
	if rec.Code != 200 { t.Errorf("got %d", rec.Code) }
	// decode rec.Body and check status == "ok"
}
```
Write a test for all three handlers, including the 400 case for `/echo` with no `msg`. This recorder pattern is how you'll test every server from here on.

---

## Lab 21 — `taskapi`: In-Memory CRUD API 🧪

### Scenario
A full REST resource: create, read, update, delete tasks. The heart of every backend.

### REST concepts
The four CRUD verbs mapped to HTTP methods, path parameters, request body decoding, proper status codes (201/200/204/400/404), input validation.

### The REST contract
```
GET    /tasks          → 200  list all tasks
POST   /tasks          → 201  create (body: {"title":"...","done":false})
GET    /tasks/{id}     → 200  one task  (404 if missing)
PUT    /tasks/{id}     → 200  update    (404 if missing, 400 if bad body)
DELETE /tasks/{id}     → 204  delete    (404 if missing)
```

### Requirements
- Store tasks in a `map[string]Task` guarded by a `sync.Mutex` (the HTTP server calls handlers **concurrently** — without the mutex you have a data race; run `go test -race`).
- Generate IDs (a counter, or `github.com/google/uuid` — Markhaur uses UUIDs, so practice here).
- **Validate** on create/update: reject empty titles with `400` and a JSON error body `{"error":"title is required"}`.
- Use the right status codes. `201 Created` for POST (with the created object in the body). `204 No Content` for DELETE (empty body). `404` when an ID doesn't exist. Getting these right is what separates a REST API from "some endpoints".
- Read path params with `r.PathValue("id")` (Go 1.22+).

### Design hint — a store type
Separate your storage from your handlers:
```go
type Store struct {
	mu    sync.Mutex
	tasks map[string]Task
	// nextID or use uuid
}
func (s *Store) Create(t Task) Task { ... }
func (s *Store) Get(id string) (Task, bool) { ... }
func (s *Store) All() []Task { ... }
func (s *Store) Update(id string, t Task) (Task, bool) { ... }
func (s *Store) Delete(id string) bool { ... }
```
This separation is a preview of the **repository pattern** you'll use in Markhaur. Handlers should be thin: parse request → call store → write response.

### Testing 🧪
This is your biggest test suite yet. Use `httptest.NewServer(mux)` and your `httpx` client from Lab 7 (nice full-circle moment — your client testing your server), or `NewRecorder`. Test:
- POST creates and returns 201 + the task with an ID
- GET /tasks/{id} returns it
- GET on a missing ID returns 404
- POST with empty title returns 400
- DELETE returns 204, then GET returns 404
- Run everything with `-race`.

---

## Lab 22 — `middleware`: Cross-Cutting Concerns

### Scenario
Add logging, request IDs, panic recovery, and CORS to your task API — **without touching a single handler**. This is the power of middleware.

### REST concepts
The middleware pattern (`func(http.Handler) http.Handler`), handler chaining, `context` for request-scoped values, centralized error/panic handling.

### What to build
Middleware you wrap around your `taskapi` mux:
1. **Logging** — log every request: method, path, status, duration. (Wrap `http.ResponseWriter` to capture the status code — it isn't exposed by default; this is a classic, instructive puzzle.)
2. **Request ID** — generate a short ID per request, put it in the response header `X-Request-ID` and in the request `context` so logs can include it.
3. **Recovery** — `recover()` from panics in any handler and return a clean `500` instead of crashing the whole server.
4. **CORS** — set `Access-Control-Allow-Origin` etc. so a browser could call your API.

### The pattern
```go
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		slog.Info("request",
			"method", r.Method, "path", r.URL.Path,
			"status", rw.status, "dur", time.Since(start))
	})
}

// Chain them:
handler := Logging(RequestID(Recovery(mux)))
```

### The `statusRecorder` puzzle
`http.ResponseWriter` doesn't let you read back the status code you wrote. To log it, embed the writer and intercept `WriteHeader`:
```go
type statusRecorder struct {
	http.ResponseWriter
	status int
}
func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
```
Understand *why* this works (method promotion via embedding — straight from your OOP labs) before moving on.

### Test it
- `curl` a normal request and watch the structured log line appear.
- Add a `/panic` handler that deliberately panics; confirm the server returns 500 and **keeps running**.

---

## Lab 23 — `weatherbff`: A Backend-for-Frontend 🧪

### Scenario
Your server becomes a **client too**. Build an API that, given a city, calls Open-Meteo and REST Countries behind the scenes and returns one clean, combined JSON response. This is the "backend for frontend" (BFF) pattern — extremely common in real systems.

### REST concepts
Server-as-client, request timeouts propagated via context, upstream error handling, response shaping (you design the output contract).

### The endpoint you're building
```
GET /api/city/Lahore
```
returns *your* clean shape (not the messy upstream shapes):
```json
{
  "city": "Lahore",
  "country": "Pakistan",
  "coordinates": { "lat": 31.558, "lon": 74.35 },
  "weather": { "temp_c": 38.1, "conditions": "Clear sky" },
  "currency": "Pakistani rupee"
}
```

### Requirements
- The handler geocodes the city, then concurrently calls weather + country (reuse Lab 15's logic, now server-side).
- **Propagate the request's context** (`r.Context()`) into your upstream calls, so if the client disconnects or your own timeout fires, the upstream calls cancel too. This is a crucial real-world detail beginners miss.
- **Map upstream failures to sensible status codes:** unknown city → `404`; upstream timeout/5xx → `502 Bad Gateway` (you're the gateway); bad input → `400`.
- Set a total timeout for the whole handler (e.g. `context.WithTimeout(r.Context(), 5*time.Second)`).

### Testing 🧪
Point your BFF's upstream base URLs at `httptest` servers you control (this is *exactly* why Lab 7 made base URLs configurable). Serve canned geocode/weather/country responses and assert your combined output is correct. Then make one upstream return 500 and assert your BFF returns 502. You're now testing a service that depends on other services — without any network. This is the real skill.

### Why this is the most important lab in Tier 3–4
This is a microservice. It's a client and a server at once. It handles concurrency, timeouts, context, and error mapping. If you can build and test this, you understand how Careem-scale backends are wired together.

---

## Lab 24 — `authapi`: Protecting Your API

### Scenario
Lock down the task API so only requests with a valid key/token can modify data.

### REST concepts
Authentication middleware, `Authorization` header, `401 Unauthorized` vs `403 Forbidden`, public vs protected routes, bearer tokens.

### Requirements
- Add auth middleware that checks for `Authorization: Bearer <token>`.
- Compare against a token from an env var (`API_TOKEN`). Missing/malformed header → `401`; present but wrong → `403`.
- Make **reads public** but **writes protected**: `GET /tasks` needs no auth; `POST/PUT/DELETE` do. (Apply the middleware selectively — a good exercise in composing routers/mux.)
- Return `WWW-Authenticate: Bearer` on 401 (the correct HTTP behavior).

### Try it
```bash
curl localhost:8080/tasks                          # 200, no auth needed
curl -X POST localhost:8080/tasks -d '{"title":"x"}'   # 401
curl -X POST localhost:8080/tasks \
  -H "Authorization: Bearer $API_TOKEN" -d '{"title":"x"}'   # 201
```

### The lesson
- Use `crypto/subtle.ConstantTimeCompare` for token comparison, not `==`. Comparing secrets with `==` leaks timing information — a real (if subtle) vulnerability. Learning this now matters.
- **401 vs 403:** 401 = "I don't know who you are" (no/invalid credentials). 403 = "I know who you are, but you can't do this". This distinction confuses people for years — get it straight now.

### Stretch (big — the bridge to Markhaur)
Swap the static token for **real JWTs** using `github.com/golang-jwt/jwt/v5`: a `POST /login` endpoint that checks a username/password and returns a signed JWT; middleware that verifies the JWT signature and expiry. This is *exactly* Markhaur's auth model — doing it here on a toy API first will make Markhaur far less intimidating.

---

## Lab 25 — `linkstash`: URL Shortener REST API (Capstone) 🧪

### Scenario
The capstone. Build a complete, real REST service: a URL shortener (like bit.ly). It ties together **everything** — routing, CRUD, path params, JSON, middleware, auth, persistence, redirects, and a full test suite.

### REST concepts
Everything from Tier 4, plus HTTP redirects (`302`), a mix of JSON API endpoints and browser-facing routes, and file-based persistence.

### The full contract
```
POST   /api/links            → 201  create short link
                                body: {"url":"https://example.com/very/long"}
                                resp: {"code":"a1B2c","short":"http://localhost:8080/a1B2c","url":"..."}
GET    /api/links            → 200  list all links with hit counts   (protected)
GET    /api/links/{code}     → 200  stats for one link
DELETE /api/links/{code}     → 204  delete a link                    (protected)
GET    /{code}               → 302  redirect to the original URL, increment hit counter
```

### Requirements
- **Short code generation:** random 5–7 char base62 string; ensure uniqueness (regenerate on collision).
- **Redirect:** `GET /{code}` issues `http.Redirect(w, r, target, http.StatusFound)` and increments a hit counter (mutex-protected).
- **Validation:** reject non-URLs on create (`400`); use `url.ParseRequestURI`.
- **Persistence:** save the link map to a JSON file on every write; load it on startup. (Markhaur uses Postgres — here, a JSON file teaches the same "state must survive restarts" lesson without the DB setup.)
- **Middleware:** logging + recovery from Lab 22 on everything; auth from Lab 24 on the list/delete endpoints.
- **Graceful shutdown:** catch `SIGINT`, stop accepting new requests, finish in-flight ones, flush the file to disk. Use `http.Server.Shutdown(ctx)` with `signal.NotifyContext`. This is a real production requirement people forget.

### Testing 🧪 — the real deal
A full integration test suite with `httptest.NewServer`:
- Create a link → 201, capture the code
- Hit `GET /{code}` → 302 with correct `Location` header (use a client that does *not* auto-follow redirects: `client.CheckRedirect = func(...) error { return http.ErrUseLastResponse }`)
- Verify the hit counter incremented via `GET /api/links/{code}`
- Delete without auth → 401; with auth → 204
- Invalid URL on create → 400
- Run with `-race`

### Why this is the finish line
When this works, you've built a complete backend service with authentication, persistence, middleware, and a real test suite — using only the standard library. You now understand every layer of the Markhaur project before you even start it. Push it to GitHub with a good README (endpoints table, example `curl`s, how to run). **This is a portfolio project you can show in interviews.**

---
---

## Reference — All APIs Used (all free, most need no key)

| API | Base URL | Key? | Used in |
|---|---|---|---|
| Open-Meteo Forecast | `https://api.open-meteo.com/v1/forecast` | No | 1, 2, 14, 15, 23 |
| Open-Meteo Geocoding | `https://geocoding-api.open-meteo.com/v1/search` | No | 2, 11, 15, 23 |
| REST Countries | `https://restcountries.com/v3.1` | No | 3, 15, 23 |
| Frankfurter (currency) | `https://api.frankfurter.dev/v1` | No | 4 |
| Free Dictionary | `https://api.dictionaryapi.dev/api/v2` | No | 5 |
| ip-api | `http://ip-api.com/json` | No | 6 |
| GitHub REST | `https://api.github.com` | Optional (higher limits) | 8, 9 |
| Hacker News | `https://hacker-news.firebaseio.com/v0` | No | 12 |
| NASA APOD | `https://api.nasa.gov/planetary/apod` | Yes (DEMO_KEY works) | 13 |
| USGS Earthquakes | `https://earthquake.usgs.gov/fdsnws/event/1/query` | No | 16 |
| CoinGecko | `https://api.coingecko.com/api/v3` | No | 17 |
| Open Library | `https://openlibrary.org` | No | 18 |
| Open Trivia DB | `https://opentdb.com` | No | 19 |
| TimeAPI | `https://timeapi.io/api` | No | 15 |

> APIs change. If an endpoint stops working, open its base URL in a browser and check the current docs — that's a normal part of the job. All of these were verified working as of mid-2026.

---

## Skills Progression — What Each Tier Builds

**Tier 1** — the five-step pattern becomes automatic. JSON decoding, query params, error handling, reading real API docs.

**Tier 2** — production-grade clients: your own reusable client package, headers, auth, pagination, retries with backoff, caching, and bounded concurrency. This is the stuff that separates "works on my machine once" from "runs reliably in production".

**Tier 3** — orchestration. Combining APIs, running independent calls concurrently, graceful degradation. This is a huge fraction of real backend work.

**Tier 4** — you become the server. Routing, CRUD, status codes, middleware, auth, persistence, `httptest`, graceful shutdown. By Lab 25 you've built a complete service with the standard library.

**Then → Markhaur.** Every concept the goat-farm project needs — REST design, CRUD, auth/JWT, middleware, the repository pattern, testing HTTP with `httptest`, concurrency — you'll have already practiced here. Markhaur just adds a real database (Postgres + sqlc) and a bigger domain. You'll be ready.

---

## Sources

- [Open-Meteo — Free Weather API](https://open-meteo.com/)
- [REST Countries API](https://restcountries.com/)
- [Frankfurter — Free Exchange Rates API](https://frankfurter.dev/)
- [Nominatim Usage Policy](https://operations.osmfoundation.org/policies/nominatim/)

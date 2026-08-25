# Pokedex CLI

A Guided Project from [boot.dev](https://www.boot.dev): a REPL Pokedex that talks to the [PokeAPI](https://pokeapi.co/). You browse location areas, explore Pokemon in those areas, try to catch them, and inspect the ones you caught.

```bash
go run .
```

---

## What this project taught me

### API null values: why `*string` in the API struct

PokeAPI pagination returns `"previous": null` on the first page. In Go, `encoding/json` unmarshals JSON `null` into the zero value of the field.

- A plain `string` cannot represent "missing". Its zero value is `""`, which looks like a real empty URL.
- A `*string` can be `nil`. That is how we tell "there is no previous page" apart from an empty string.

```go
type LocationAreas struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	// ...
}
```

When using it, check for `nil` before dereferencing:

```go
if res.Previous != nil {
	conf.Previous = *res.Previous
} else {
	conf.Previous = ""
}
```

`Next` is a `string` here because the API still sends a URL until the last page; `Previous` is a pointer because the first page is explicitly `null`.

### `bufio`, especially `bufio.Scanner`

The REPL reads one line at a time from stdin. `bufio.Scanner` wraps `os.Stdin`, splits on newlines, and gives you each line with `Scan()` / `Text()`:

```go
scanner := bufio.NewScanner(os.Stdin)

for {
	fmt.Print("Pokedex > ")
	scanner.Scan()
	input := cleanInput(scanner.Text())
	// ...
}
```

`Scanner` is the right tool for line-oriented input. It buffers reads so you are not calling `Read` for every byte, and it stops at each newline without you writing that loop yourself.

### How the cache works

HTTP responses are cached in memory so repeating `map` / `explore` / `catch` does not hit the network every time.

- Key: the request URL
- Value: the raw response body (`[]byte`) plus `createdAt`
- `Add` / `Get` are protected by `sync.RWMutex` because a background goroutine also mutates the map
- On a cache hit, `getData` returns the stored bytes and skips `http.Get`

Entries do not live forever. `NewCache` starts a reap loop that deletes anything older than the interval (20 seconds in `main.go`).

### `time.NewTicker` with a goroutine

The reap loop should not block the REPL. `NewCache` starts it in the background:

```go
go cache.reapLoop(interval)
```

Inside `reapLoop`, `time.NewTicker(interval)` fires on a channel (`ticker.C`) at a fixed interval. `for range ticker.C` waits for each tick, then deletes stale entries. `defer ticker.Stop()` releases the ticker when the loop ends (it does not end in this app, but stopping tickers is the correct habit so they do not leak).

### Shared, mutable state using `config` — and why

Commands are separate functions (`commandMap`, `commandCatch`, …). They still need to share:

- pagination URLs (`Next`, `Previous`)
- the HTTP cache
- the caught Pokemon map (`Pokedex`)
- the command registry

A `config` struct holds that state. Every callback receives `*config`, not a copy:

```go
type config struct {
	commands map[string]cliCommand
	Pokedex  map[string]pokeapi.Pokemon
	Next     string
	Previous string
	cache    *pokecache.Cache
}
```

A pointer is required because maps and pagination must be updated in place. If commands received `config` by value, `map` would update a copy of `Next`/`Previous` and the next command would not see it. The same is true for adding a caught Pokemon to `Pokedex`.

### `internal` packages in the file structure

```
pokedex/
  main.go, repl.go, command_*.go   # CLI (package main)
  internal/
    pokeapi/                       # HTTP client + JSON structs
    pokecache/                     # in-memory cache
```

Go treats `internal/` as private to this module. Other modules cannot import `github.com/belalelnady/pokedex/internal/pokeapi`. That keeps the API client and cache as implementation details of this project, not a public library.

### Table-driven testing and the `testing` package

Go tests live in `*_test.go` files. `go test ./...` runs functions named `TestXxx(t *testing.T)`.

Table-driven tests define a slice of cases (input + expected) and loop over them. One test function covers many inputs without copy-paste:

```go
cases := []struct {
	input    string
	expected []string
}{
	{input: "  hello  world  ", expected: []string{"hello", "world"}},
	{input: "HellO WOrlD", expected: []string{"hello", "world"}},
}

for _, c := range cases {
	actual := cleanInput(c.input)
	// compare actual vs c.expected with t.Errorf / t.Fatalf
}
```

`t.Errorf` records a failure and continues. 
`t.Fatalf` stops that test immediately. 
`t.Run` (used in the cache tests) names subtests so a single failing case is easy to spot.

### `strings.Reader`, buffers, and `bufio.NewReader`

`bufio.Scanner` and `bufio.NewReader` both wrap an `io.Reader`. 
In the REPL that reader is `os.Stdin`.
In tests you do not want a real keyboard.

- `strings.NewReader("hello world\n")` turns a string into an `io.Reader`
- `bytes.Buffer` is a writable/readable in-memory buffer (useful when you want to capture output or feed input you built yourself)
- `bufio.NewReader(reader)` adds buffering and helpers like `ReadString('\n')`

That is how you unit-test line reading: wrap a `strings.Reader` (or a `bytes.Buffer`) instead of `os.Stdin`, then scan or read lines the same way the REPL does.

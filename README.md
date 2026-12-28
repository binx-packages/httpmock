# httpmock

Pretends to be the servers that your program calls, for its tests, for [BinX](https://binx-lang.org). In Laravel this is `Http::fake()`, with `Http::assertSent` and `preventStrayRequests`.

```binx
import http
import httpmock
import weather

fn test_a_cold_city_is_warned() -> ! {
  let api = httpmock.fake([
    httpmock.get('api.example.com/cities/{name}').answer(http.json(weather.City("Chibougamau", -31))),
    httpmock.post("api.example.com/alerts").answer(http.text("").status(201)).times(1),
  ])

  assert_eq(weather.warn("chibougamau"), true)
  api.stop()
}
```

- **Your program doesn't change**, nor its addresses: `https://` too. Nothing leaves it.
- **Failures say what came instead**, and which part of it was different.
- **No request gets out by accident**: one that no rule takes fails, and the test with it.
- **A real server when you need one**: for connections that drop, answers that stop halfway, or never come.
- **Records real servers** the first time and plays it back from then on, without passwords, tokens and cookies.

## Installing

```sh
binx add github.com/binx-packages/httpmock
binx allow httpmock
```

It needs the network (a real server on this computer, and recording) and files (the recordings).

[`examples/weather_test.bx`](examples/weather_test.bx) tests a whole small program.

## Contents

- [Three ways](#three-ways)
- [Which requests](#which-requests)
- [What they get](#what-they-get)
- [How many](#how-many)
- [What came](#what-came)
- [When something is wrong](#when-something-is-wrong)
- [A real server](#a-real-server)
- [Recording](#recording)
- [From Laravel](#from-laravel)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Speed](#speed)
- [Limits](#limits)
- [Tests](#tests)
- [License](#license)

## Three ways

| | Answers | Your program |
|---|---|---|
| `httpmock.fake([rules])` | Inside the program | Stays as it is |
| `httpmock.serve([rules])` | From a real server on this computer | Needs the address: `api.address` |
| `httpmock.record("tests/tapes/weather.json")` | From a file, that the real servers filled | Stays as it is |

Each gives an `httpmock.Mock`. Call `stop()` at the end of the test: it checks everything, and requests go to real servers again.

`fake` is for the process that calls it and all that it starts afterwards, `http.pool` included. The first rule that fits answers, in the order you wrote them.

## Which requests

`httpmock.get(address)`, `post`, `put`, `patch`, `delete`, `head`, `any` for all methods, and `on("PURGE", address)`.

| Address | Is for |
|---|---|
| `"/orders"` | This path at any host |
| `"api.example.com/orders"` | Only there. With `https://` in front, only over https |
| `"api.example.com/orders/*"` | `*` is any text |
| `'/orders/{id}'` | `{id}` is one part of the path. In single quotes, as routes |
| `"/orders?page=2"` | With this in the query. More may be there |
| `"*"` | Everything |

Then say more, as much as you want:

```binx
httpmock.post("api.example.com/orders")
  .token("s3cret")
  .query("lang", "fr")
  .json_has(Wanted("Laval"))
```

| | |
|---|---|
| `query(name, value)`, `query_like(name, pattern)`, `has_query(name)`, `without_query(name)` | `*` in a pattern is any text |
| `only_query()` | Nothing in the query but what the rule names |
| `header(name, value)`, `header_like`, `has_header`, `without_header` | |
| `token(token)`, `basic_auth(user, password)` | The header `Authorization` |
| `json(value)` | The body is this value. The order of fields and `1` or `1.0` don't matter |
| `json_has(value)` | The same, and objects may have more fields |
| `form(name, value)` | A field of a form |
| `body(text)`, `body_like(pattern)`, `body_bytes(data)` | |
| `test(fn(got) => ...)` | Your function says. A regular expression goes here, with the package [`regex`](https://github.com/binx-packages/regex) |

## What they get

Any `http.Response`: `http.json(value)`, `http.text("down").status(503)`, `http.redirect(...)`. Without one, an empty 200.

| | |
|---|---|
| `answer(response)` | |
| `then(response)` | What the next request gets. The last one stays |
| `answer_with(fn(got) => ...)` | Made from the request |
| `after(ms)` | The answer comes so much later |
| `real()` | Asks the real server. For a few addresses, before `httpmock.any("*")` |
| `breaks("dropped")` | None: your program gets `Unavailable`, as from a server that can't be reached |
| `breaks` in [other ways](#a-real-server), `slowly(bytes, every_ms)` | Only with a real server |

```binx
httpmock.get("/cities/laval").answer(http.text("").status(503)).then(http.json(city))

httpmock.any('/cities/{name}').answer_with(fn(got: httpmock.Got) => http.text(got.param("name").text() ?? ""))
```

`after`, `breaks` and `slowly` are about the answer before them.

## How many

| | |
|---|---|
| `times(2)` | Exactly. A third request is for the next rule that fits, or a failure |
| `at_least(1)`, `at_most(3)` | |
| `named("the order")` | What messages call the rule |

Without any, a rule may be used as often as you like, or never.

## What came

These stop the test when they don't hold. They take a rule, so everything above works in them:

```binx
api.assert_sent(httpmock.post("/alerts").json(["cold"]))
api.assert_not_sent(httpmock.delete("*"))
```

| | |
|---|---|
| `assert_sent(rule)`, `assert_not_sent(rule)`, `assert_sent_times(rule, 2)` | |
| `assert_sent_count(3)`, `assert_nothing_sent()` | Of all requests |
| `assert_in_order([rules])` | Others may be between them |
| `check()` | No problems so far. `stop()` does it too |
| `problems()` | The same as a list |
| `received()` | Every request, as an `httpmock.Got` |
| `count(rule)` | How many fit |
| `add(rule)`, `forget()` | One more rule; forget what came |
| `stop()`, `cancel()` | The end, with and without the check |

| `httpmock.Got` | |
|---|---|
| `method`, `address`, `headers`, `body`, `data` | `data` is the body as bytes |
| `header(name)`, `query(name)`, `form(name)`, `param(name)` | `got.query("page").int() ?? 1`, as in a route |
| `host()`, `path()`, `query_string()` | |

`json.decode(got.body)` reads the body into a type.

## When something is wrong

```
httpmock: POST https://api.example.com/orders came, and no rule takes it
    the nearest is POST api.example.com/orders:
      header X-Shop: expected "laval", and it isn't there
      json lines[1].qty: expected 2, got 3
  GET /cities/* was called 0 times, expected 1
```

A request that no rule takes fails in your program (`NotFound`), and the test fails too, even when your program catches it.

## A real server

For what can only go wrong on a real connection. Your program needs a setting for the address, which `http.base_url` is for:

```binx
let server = httpmock.serve([
  httpmock.get("/up").breaks("dropped").then(http.text("ok")).times(2),
])
assert_eq(weather.is_up(server.address), false)
assert_eq(weather.is_up(server.address), true)
server.stop()
```

| `breaks` | |
|---|---|
| `"dropped"` | Closes without a word |
| `"no-answer"` | Never answers: tries your time limit |
| `"half-head"`, `"half-body"` | Closes in the middle |
| `"not-http"`, `"bad-chunks"` | Sends nonsense |
| `"endless"` | A body without an end: tries your `max_size` |

`slowly(100, 50)` sends 100 bytes of the body every 50 milliseconds. A request that no rule takes gets a 501 with the reason as its text.

`httpmock.serve_with(rules, httpmock.Serving(...))` has settings: `port` (any free one), `cert` and `key` (files; then it's https, and your program needs `with_ca`), and `most_bytes` of a body (64 MB). It listens on 127.0.0.1 only.

**When the program can't take another address**, and calls plain `http://`: `env.set("HTTP_PROXY", server.address)` sends all its requests here, and rules can name hosts.

## Recording

```binx
fn test_the_weather() -> ! {
  let tape = httpmock.record("tests/tapes/weather.json")
  let warned = weather.warn("laval")
  tape.stop()
}
```

The first time the real servers answer, and `stop` writes the file. From then on the file answers, without the internet. Delete it to record again. A test that fails writes nothing.

**Secrets are removed** before writing: the values of headers, of the query, and of fields in JSON and forms whose names say so (`Authorization`, `Cookie`, `Set-Cookie`, `X-Api-Key`, `password`, `access_token`, `client_secret`, `card_number`...). A removed value of 8 characters or more is removed from everywhere else in that call too. **Look at the file before you commit it all the same**: a name can't tell everything, and a secret in the path of an address stays, unless it was in one of those places too.

| `httpmock.Tape` | | for `httpmock.record_with` |
|---|---|---|
| `path` | | The file |
| `mode` | `"once"` | `"play"` never asks a real server, for CI; `"add"` plays, and records what is new; `"record"` records everything again |
| `hide`, `keep` | none | More names that are secrets, and names that may stay |
| `clean` | none | `fn(call: httpmock.Taped) -> httpmock.Taped`, for the rest |
| `same_body` | `true` | Another body is another request |
| `again` | `false` | An answer may be played more than once |
| `waits` | `false` | Answers take as long as the real ones did |
| `only_reading` | `false` | Only GET, HEAD and OPTIONS go to real servers |

Rules that you `add` go before the tape. `httpmock.read_tape(path)` gives the calls, to try them on a server of yours:

```binx
for call in httpmock.read_tape("tests/tapes/weather.json") {
  let got = call.got()
  let res = app.answer(http.incoming(call.method, got.path()))
  assert_eq(res.code, call.code)
}
```

## From Laravel

| Laravel | Here |
|---|---|
| `Http::fake(['api.example.com/*' => Http::response($data, 201)])` | `httpmock.fake([httpmock.any("api.example.com/*").answer(http.json(data).status(201))])` |
| `Http::fake()` | `httpmock.fake([httpmock.any("*")])` |
| `Http::sequence()->push(...)->push(...)` | `.answer(...).then(...)` |
| `Http::fake(fn ($request) => ...)` | `httpmock.any("*").answer_with(fn(got) => ...)` |
| `Http::preventStrayRequests()` | Always |
| `Http::allowStrayRequests(['...'])` | `httpmock.any("...").real()` |
| `Http::failedConnection()` | `.breaks("dropped")`, with `serve` |
| `Http::assertSent`, `assertNotSent`, `assertSentCount`, `assertNothingSent`, `assertSentInOrder` | The same names, `assert_in_order` for the last |
| `Http::recorded()` | `api.received()` |

BinX's own `http.fake({...})` is enough for fixed answers. This package adds the rest.

## Compared with Go and Rust

[jarcoal/httpmock](https://github.com/jarcoal/httpmock) 1.4, [gock](https://github.com/h2non/gock) 1.2, [go-vcr](https://github.com/dnaeon/go-vcr) 4 with Go's own `httptest`, and the crates [wiremock](https://crates.io/crates/wiremock) 0.6 and [mockito](https://crates.io/crates/mockito) 1.7.

| | httpmock | jarcoal | gock | httptest, go-vcr | wiremock | mockito |
|---|---|---|---|---|---|---|
| Inside the program, any address | yes | yes | yes | go-vcr | no | no |
| A real server | yes | no | no | httptest | yes | yes |
| https server | with your certificate | | | httptest makes one | no | no |
| Method, path, query, headers, body | yes | yes | yes | your code | yes | yes |
| Regular expressions | with `test` | yes | yes | your code | yes | yes |
| JSON, whole and in part | yes | your code | whole | your code | yes | yes |
| Answers in sequence | yes | yes | with several rules | your code | with several rules | with several rules |
| An answer made from the request | yes | yes | yes | yes | yes | yes |
| Delays | yes | yes | yes | your code | yes | no |
| Dropped connections, half answers | yes, `serve` | an error instead | an error instead | your code | dropped | your code |
| How many times | yes | yes | yes | no | yes | yes |
| Says which part was different | yes | the method or address | no | no | lists what came | for the last request |
| Checks at the end by itself | `stop()` | no | no | no | yes | no |
| Records and plays | yes | no | no | go-vcr | no | no |
| Removes secrets from the recording | yes, and more with `clean` | | | your code | | |

## Speed

| Microseconds | httpmock | httpmock (tuned) | Go, jarcoal | Go, gock | Go, httptest | Rust, wiremock | Rust, mockito |
|---|---|---|---|---|---|---|---|
| A call inside the program, 1 rule | 2.1 | 2.1 | 0.7 | 0.8 | | | |
| A call inside the program, the last of 100 rules | 31.3 | 31.3 | 0.7 | 129.7 | | | |
| A POST whose JSON is compared | 3.7 | 3.7 | 2.8 | 5.1 | | | |
| Starting and ending one | 2.6 | 2.5 | 0.3 | 1.5 | | | |
| A call to a real server | 35.2 | 37.9 | | | 54.7 | 53.8 | 127.0 |

`bench/run.sh` measured this on an Apple M-series laptop with 8 cores, the best of 30 rounds, with other programs running (a load of 34). "Tuned" is `binx build --unchecked`. The calls include each language's own HTTP client. **Inside the program it is slower than jarcoal's**: each request goes to a process that counts, and rules are tried one after the other, while jarcoal finds a fixed address in a map.

## Limits

- **Inside the program, a request always gets an answer.** `http.fake`, which this builds on, can't make the client fail with `Unavailable`, and a client's `timeout` doesn't count there. Use `serve` for both.
- **Inside the program, a body that isn't UTF-8 arrives empty**, and the `Content-Type` that `http` adds isn't seen, unless your program sets it in `with_headers`. When such a request is recorded, the real server gets the type that the body looks like. With `serve` everything is there.
- **Only what goes through `http`**: not `websocket`, a database, or your own `net` connections, nor `http.request().upgrade(...)`.
- **Answers are whole**: `http.stream` and `http.events` aren't sent; use `slowly`.
- **HTTP/1.1 only.**
- **No certificate is made for you** with https.
- **A recording doesn't keep the client's settings**: a real call has 30 seconds, and no certificate of yours.

## Tests

`./test.sh` runs 59 tests and requires every line of the package to run. Some of what they do:

- **Broken bytes**: 15 requests that are none, bodies in chunks and pieces, several requests in a row, and connections that close in the middle, with and without TLS.
- **2,000 random calls with a secret** in a header, a field or a group: it is nowhere in what would be written, also not encoded as in an address or in JSON.
- **Recordings** of a real server on this computer, played back in every mode.
- **Every message** above, word by word.

## License

[Apache License, Version 2.0](LICENSE)

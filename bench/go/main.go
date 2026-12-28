// The same calls as speed.bx, with jarcoal/httpmock, gock and net/http/httptest.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/h2non/gock"
	"github.com/jarcoal/httpmock"
)

type Order struct {
	ID    int      `json:"id"`
	City  string   `json:"city"`
	Lines []string `json:"lines"`
}

var order = Order{7, "Trois-Rivières", []string{"poutine", "tourtière", "bagel"}}

func measure(who, name string, times int, work func()) {
	best := time.Hour
	for round := 0; round < 10; round++ {
		start := time.Now()
		for i := 0; i < times; i++ {
			work()
		}
		best = min(best, time.Since(start))
	}
	fmt.Printf("%s\t%s\t%d\n", who, name, best.Nanoseconds()/int64(times))
}

func read(res *http.Response, err error) {
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if string(body) != "ok" {
		panic("another answer")
	}
}

func post() (*http.Response, error) {
	body, _ := json.Marshal(order)
	return http.Post("https://api.example.com/orders", "application/json", bytes.NewReader(body))
}

const (
	one   = "A call inside the program, 1 rule"
	many  = "A call inside the program, the last of 100 rules"
	js    = "A POST whose JSON is compared"
	start = "Starting and ending one"
	real  = "A call to a real server"
)

func main() {
	ok := httpmock.NewStringResponder(200, "ok")
	httpmock.Activate()
	httpmock.RegisterResponder("GET", "https://api.example.com/orders", ok)
	measure("jarcoal", one, 1000, func() { read(http.Get("https://api.example.com/orders")) })
	httpmock.DeactivateAndReset()

	httpmock.Activate()
	for i := 0; i < 100; i++ {
		httpmock.RegisterResponder("GET", fmt.Sprintf("https://api.example.com/orders/%d", i), ok)
	}
	measure("jarcoal", many, 1000, func() { read(http.Get("https://api.example.com/orders/99")) })
	httpmock.DeactivateAndReset()

	httpmock.Activate()
	httpmock.RegisterMatcherResponder("POST", "https://api.example.com/orders", httpmock.NewMatcher("order", func(r *http.Request) bool {
		var got Order
		if json.NewDecoder(r.Body).Decode(&got) != nil {
			return false
		}
		return got.ID == order.ID && got.City == order.City && len(got.Lines) == 3
	}), ok)
	measure("jarcoal", js, 1000, func() { read(post()) })
	httpmock.DeactivateAndReset()

	measure("jarcoal", start, 200, func() {
		httpmock.Activate()
		httpmock.RegisterResponder("GET", "/a", ok)
		httpmock.DeactivateAndReset()
	})

	gock.New("https://api.example.com").Get("/orders").Persist().Reply(200).BodyString("ok")
	measure("gock", one, 1000, func() { read(http.Get("https://api.example.com/orders")) })
	gock.Off()
	for i := 0; i < 100; i++ {
		gock.New("https://api.example.com").Get(fmt.Sprintf("/orders/%d$", i)).Persist().Reply(200).BodyString("ok")
	}
	measure("gock", many, 1000, func() { read(http.Get("https://api.example.com/orders/99")) })
	gock.Off()
	gock.New("https://api.example.com").Post("/orders").JSON(order).Persist().Reply(200).BodyString("ok")
	measure("gock", js, 1000, func() { read(post()) })
	gock.Off()
	measure("gock", start, 200, func() {
		gock.New("https://api.example.com").Get("/a").Reply(200)
		gock.Off()
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") }))
	measure("httptest", real, 300, func() { read(http.Get(server.URL + "/orders")) })
	server.Close()
}

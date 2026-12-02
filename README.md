# friendly-neighborhood
A website for doing things with your neighbors

## Development

Behaviour is specified first in Gherkin under [`features/`](features/) and run with
[godog](https://github.com/cucumber/godog) as part of the normal Go test suite:

```sh
go test ./...                 # everything
go test -v ./features/        # feature specs, with scenario-by-scenario output
```

Run the site locally (there's no sign-up yet, so seed a demo account):

```sh
DEMO_USER=alice DEMO_PASSWORD=secret go run ./cmd/server   # http://localhost:8080/login
```

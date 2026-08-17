# bmi-range-reporter

A small Go command that computes body mass index from metric or imperial inputs and reports the corresponding category. It uses only the standard library and can emit either a plain text summary or JSON.

Metric input: `bmi --kg 70 --cm 175`. Imperial input: `bmi --lb 154 --in 69`.

Add `--json` for machine-readable output.

Build and run:

```sh
go run . --kg 70 --cm 175
```

Tests: `go test ./...`.

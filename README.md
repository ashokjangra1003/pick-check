# Pick Check

Compare barcode scans with a picking list and highlight discrepancies.

**Go 1.22+** · Standard library · Signed counters

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers one missing and one extra item. To try your own data, send one JSON object to standard input.

```json
{"expected":{"a":2,"b":1},"scans":["a","b","c"]}
```

The result is written to standard output.

```json
{"a":1,"c":-1}
```

## How it works

Each scan represents one item. Positive differences mean missing units. Negative differences indicate extra scans, including unexpected SKUs. Fully matched lines disappear.

Read [the implementation](check_pick.go) and [the test cases](check_pick_test.go) together. The tests also cover a complete pick and a blank scan. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Retain the scan position that caused the first overage.

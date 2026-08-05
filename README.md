# gradeavg

Weighted grade averages from a CSV gradebook and a JSON weights file.
Blank cells get skipped and the remaining weights renormalise, so one
missing quiz does not drag the average to zero.

go run . grades.csv --weights weights.json

weights.json maps the column names that count:

{"quiz": 0.3, "exam": 0.5, "essay": 0.2}

Output is a table by default; `--json`, `--sort average` and `--min 70`
change the shape. Run the tests with `go test ./...`.

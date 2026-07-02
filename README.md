# gradeavg

Weighted grade averages from a CSV gradebook and a JSON weights file.
Blank cells get skipped and the remaining weights renormalise, so one
missing quiz does not drag the average to zero.

go run . grades.csv --weights weights.json

# AI usage

Tool: Claude (Anthropic), used on 15.12.2026.

What I used it for:

- Explaining what the assignment requires and which Go concepts to use
  (packages, structs, methods, interfaces, error handling, `go.mod` layout).
- Reviewing the structure of the code I wrote: package boundaries, file
  layout, naming, and whether the `library`, `shapes`, `company`, `bank`
  packages and `main.go` were organized correctly.
- Pointing out mistakes and suggesting fixes (e.g. error handling, edge cases,
  formatting) — I applied the changes myself.

What I did myself:

- Wrote all the code in the four packages (`library`, `shapes`, `company`,
  `bank`) and `main.go`.
- Wrote README.md and DECISIONS.md.
- Ran `go run .`, `gofmt -l .` and `go vet ./...`, and tested the checkpoint
  checks (duplicate book, missing book, 3-4-5 triangle, deposit 0, withdrawal
  above balance).
- Fixed every issue found during review and testing.

I can explain every function in this project at the defence.

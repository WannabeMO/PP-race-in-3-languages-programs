This is the mini project for the Programming Paradigms (PP) course in Software.
The chosen project is "The race, in three languages" and can be read about [here](https://homes.cs.aau.dk/~lego/pp26/miniprojects.html#race-three-languages).

All the PP lectures/sessions can also be read at the [website](https://homes.cs.aau.dk/~lego/pp26/index.html)
This mini project is related to [session 7 Multi-Treading](https://homes.cs.aau.dk/~lego/pp26/s7.html)

## mise tasks

mise tasks are the interface to the code: everything needed to work with it (setup, building, running each variant, the race detector, tests, measurements and cleaning up) is a task in `mise.toml`, for every language. `mise tasks` lists them.

- Run things with `mise run <task>`, so everyone runs them the same way.
- When a change adds a new way to use the code, such as a new variant, an experiment or a measurement, add a task for it in the same change. Give it a `description`, and name it `<language>:<action>` like the existing ones.

## Program output in the report

The group report (a separate repository, synced with Overleaf) quotes the program's output, so the two must stay in step. Every file in the report's `output/` folder is captured from this code, and the `.tex` file that includes it names the command and the commit:

| Report file | Captured with |
|---|---|
| `output/go-race-unsafe.txt` | `mise run go:deposit unsafe --race` |
| `output/go-race-barrier.txt` | `mise run go:deposit barrier --race` |

When a change alters what one of these commands prints, recapture the file and update the command and commit in the report as part of the same piece of work. That includes:
- a moved line in any Go file that appears in a stack trace
- a change to the printed results
- a renamed task or argument

To capture a file, run the command from the repository root, then:
- drop mise's own lines (those starting with `[go:deposit]`)
- remove the repository's path, so paths start at `go/`
- write the Go installation's path as `$GOROOT`, so `.../src/sync/waitgroup.go` becomes `$GOROOT/src/sync/waitgroup.go`

Name the commit as it is on `main`. PRs are squash-merged, which gives the code a new commit id, so recapture or update the id after the merge.

New output in the report follows the same pattern: a file in `output/`, prefixed with the language (`go-`, `java-`, `rust-`), and a row in this table.

This is the mini project for the Programming Paradigms (PP) course in Software.
The chosen project is "The race, in three languages" and can be read about [here](https://homes.cs.aau.dk/~lego/pp26/miniprojects.html#race-three-languages).

All the PP lectures/sessions can also be read at the [website](https://homes.cs.aau.dk/~lego/pp26/index.html)
This mini project is related to [session 7 Multi-Treading](https://homes.cs.aau.dk/~lego/pp26/s7.html)

## mise tasks

mise tasks are the interface to the code: everything needed to work with it (setup, building, running each variant, the race detector, tests, measurements and cleaning up) is a task in `mise.toml`, for every language. `mise tasks` lists them.

- Run things with `mise run <task>`, so everyone runs them the same way.
- When a change adds a new way to use the code, such as a new variant, an experiment or a measurement, add a task for it in the same change. Give it a `description`, and name it `<language>:<action>` like the existing ones.

# Working in this repository

Run `make check` before calling work finished, and fix what it reports. It is
also what CI runs. Don't silence a check with `//nolint`, an exclusion or a
raised limit; if a rule seems wrong for a case, stop and ask.

**Ask for permission before every commit.** Being asked to make a change is not
permission to commit it, and permission for one commit doesn't cover the next.

## Checked automatically

`make lint` (`.golangci.yml`) and `make conventions` (`internal/codecheck`) enforce:

- **Spell names out**, including where Go usually abbreviates: `request` not
  `r`, `response` not `w`, `found` not `ok`, `test` not `t`, `router` not
  `mux`, and a real word for receivers. Only `err`, `ctx` and `id` are exempt.
- **No file or package is named `helpers`, `utils`, `utilities` or `tools`**,
  alone or as one word of a longer file name. Name it for what it does.
- **One decision per function**, roughly: complexity is limited to 4.
- **Every Go file with functions has its own `_test.go` file.**
- **Functions shared by a package's test files live in
  `testing_infrastructure_test.go`**, not in one of the files that uses them.
- **No retyped values in tests.** Use the constant the code already defines.
- **Step definitions take values from the feature file as parameters.** Never
  hardcode a value, such as a neighbor's name, that a feature quotes.
- **Routes are registered only in `internal/routing`.**
- **Environment variables are read only in `internal/config`.**
- **No global variables**, apart from errors, compiled regular expressions and
  embedded files.

## Needs judgment

No tool checks these, so check them yourself and when reviewing:

- **One responsibility per type, file and package**, and the name says what it
  is. A server handles requests; it doesn't also decide which routes exist.
  Code shared between files belongs in a file named for that purpose.
- **Name things for what they are or do.** Use create, read, update and delete
  for storage operations: `Read`, not `Lookup`.
- **Write multi-step handlers as a pipeline** of small functions that each
  return a value and an error, leaving at the first error.
- **Storage concerns belong to the store**: locking, consistency and duplicate
  keys. Some duplication is fine until the shared shape is clear.
- **Load templates from their directory** instead of listing them by file name.
- **Specify behaviour first** in Gherkin under `features/`.
- **Keep feature files small.** When one fills up with example names and
  passwords, move them into named fixtures.
- **Keep each review change in its own commit**, so reviewers can see what it changed.

## Adding a rule

Use the first of these that works:

1. A golangci-lint linter or setting in `.golangci.yml`.
2. A line under "Needs judgment" above.
3. A custom rule in `internal/codecheck`, listed in `conventions_test.go`. Only
   add one when no linter can do the job and the same problem has come up more
   than once.

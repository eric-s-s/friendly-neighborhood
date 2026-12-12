# Working in this repository

Run `make check` before calling work finished, and fix what it reports. It is
also what CI runs. Don't silence a check with `//nolint`, an exclusion or a
raised limit; if a rule seems wrong for a case, stop and ask.

## Checked automatically

`make lint` (`.golangci.yml`) and `make conventions` (`internal/codecheck`) enforce:

- **Spell names out**, including where Go usually abbreviates: `request` not
  `r`, `response` not `w`, `found` not `ok`, `test` not `t`, `router` not
  `mux`, and a real word for receivers. Only `err`, `ctx` and `id` are exempt.
- **One decision per function**, roughly: complexity is limited to 4.
- **Every Go file with functions has its own `_test.go` file.**
- **No retyped values in tests.** Use the constant the code already defines.
- **Step definitions take values from the feature file as parameters.** Never
  hardcode a value, such as a neighbor's name, that a feature quotes.
- **Feature files stay small.** Past 8 different example values, move them into
  named fixtures.
- **Routes are registered only in `internal/routing`.**
- **Templates are loaded by directory**, not listed by file name.
- **Environment variables are read only in `internal/config`.**
- **No global variables**, apart from errors, compiled regular expressions and
  embedded files.

## Needs judgment

No tool checks these, so check them yourself and when reviewing:

- **One responsibility per type and package.** A server handles requests; it
  doesn't also decide which routes exist.
- **Name things for what they are or do.** Use create, read, update and delete
  for storage operations: `Read`, not `Lookup`.
- **Write multi-step handlers as a pipeline** of small functions that each
  return a value and an error, leaving at the first error.
- **Storage concerns belong to the store**: locking, consistency and duplicate
  keys. Some duplication is fine until the shared shape is clear.
- **Specify behaviour first** in Gherkin under `features/`.
- **Keep each review change in its own commit**, so reviewers can see what it changed.

## Adding a rule

When a review comment could apply again, prefer a check over a note here. Use a
golangci-lint linter if one fits. Otherwise add a rule and its test to
`internal/codecheck`, and list it in `conventions_test.go`.

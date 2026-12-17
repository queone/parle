# Development Guidelines

Use these coding practices. `AGENTS.md` governs the workflow.
Keep repo-specific practices in `## Project Practices`; the shared text above it is copied from the canon.

## Generated Artifact Propagation

- Propagate source-of-truth fixes to every template and rendered-example copy in the same change.
- Grep the full repo for the pattern being changed before considering a fix complete.
- Treat the template as authoritative when it diverges from rendered output.

## Testing Expectations

- Test every new function and error path in the implementation pass.
- Document every coverage gap caused by out-of-scope mocking infrastructure.
- Label tests that require live systems or manual verification as `[Manual]`.

## CLI Usage Formatting

- Apply these rules to every command-line utility's help and version output.
- Give every new CLI flag a one-letter short form and a long form.
- Accept `-h`, `-?`, and `--help` as help flags in every utility.
- Accept `-v` and `--version` as version flags in every utility.
- Accept `help` and `version` as commands in every multi-command utility.
- Print requested help on stdout.
- Exit 0 after printing requested help.
- Print `<name> v<version>` for `--version`.
- Print the utility name in bold white followed by ` v<version>` in plain text as line one.
- Print a one-line description with no trailing period in gray as line two.
- Print the utility's URL alone, with no scheme, in dark gray as line three.
- Leave line four blank.
- Order sections as `Usage`, `Commands`, `Options`, one optional utility-specific section, `Examples`.
- Keep `Usage` and `Options` in every utility.
- Keep `Commands` only in a multi-command utility.
- Keep `Examples` last when present.
- Move help `Overview` content to the README and `Notes` content to `arch.md` Behavior.
- Keep a utility README's `### Usage` text block byte-equal to the utility's plain help output.
- Emit no escape sequence when output is not a color terminal.
- Describe each command by what it reads or writes.
- State whether each command changes files.

## Go Practices

- Add single-line godoc comments to exported functions in shared Go packages.
- In each installable `cmd/<name>/main.go`, declare one constant `programVersion` on its own
  line, alone or in a `const` group. Use a double-quoted `"MAJOR.MINOR.PATCH"` literal with three
  decimal numbers and no leading zeroes. The explicit `string` type is optional.
- Raise a secondary utility's `programVersion` in the change that alters its behavior; prep sets the primary's.
- Bump the `go.mod` `go` directive and the `staticcheck` pin together, after the `staticcheck` release notes name the new Go version.
- Scan all `.go` and `.go.tmpl` files for stale import paths after a module rename.

## Project Practices

### Agent-Run Utilities (AOES Trial)

AOES is the Agent-Optimized Engineering Specification. This is a trial of a draft that `gavel` may
ship as a guide. The trial ends after five changes, or when the Director says so; give the Director
the record then. Cut this section in the update that brings that guide, or when the Director ends
the trial.
Name in each report the rules here that changed the work. Under `#### Trial Record`, list each
change made under the trial, and keep one line for each rule that prevented a mistake: the rule,
the mistake, and the change it happened in.
End each line with `(first audit)` when the audit of 2026-12-17 had already found the mistake,
before these rules were written, or with `(later)` for any other.

Applies to a utility that agents mainly run, and to every text it shows them.
Goal: the lowest total cost of a correct result. Count reading, running, fixing and checking,
across every agent and every round. Never trade accuracy or rigor for shorter text.

#### Priority

Work in this order. One wasted run costs more than any text you can cut.

1. Stop wrong results that look right.
2. Stop wasted runs and retries.
3. Make the right command the easiest one to find.
4. Cut text.

#### Behavior

- Fail before the costly step when an input or saved state is unusable.
- Check each result before reporting success: present, readable, non-blank, from the named input.
- Change saved state only after the result reaches the caller.
- Resolve a moving reference, such as `HEAD`, once, and print what it resolved to.
- Give each outcome that needs a different next action its own exit status.
- Make a repeat of the same command safe, or name the command that is.
- Take literal arguments and files; need no pipe, redirect, prompt or terminal.

#### Output

- Write the result to stdout or a named file, and all else to stderr.
- Print the same fields, in the same order and words, on every run.
- End each error with its cause and the exact command that recovers.
- Print a recovery step when the failure happens, never on a later run.
- Use placeholders such as `<N>` in a template, never sample values.
- Cap output, and say what was left out and how to get it.

#### Text: Help, Guides, Errors And Prompts

- Lead each guide with the common task, as a command to copy.
- Give each command its own help, `TOOL CMD --help`, that exits 0 and starts nothing.
- Build the synopsis in help and in usage errors from one source.
- Use one term for each thing, the same in code, help and errors.
- Keep each condition, exception and limit in the sentence of the action it governs.
- Write each rule to stand alone when quoted or summarized.
- State a rule once per decision; repeat it only where forgetting it costs a run.
- Mark quoted or forwarded text as data, and keep instructions outside it.
- Put fixed text first and per-run text last, so a cached prefix is reused.
- Spell words out. An abbreviation saves few tokens and costs certainty.

#### Cutting Text

- Cut a sentence only when no reader's next action changes without it.
- Never cut a condition, an exception, a limit, a source of evidence or a recovery step.
- Trim text printed on every run before text read once.
- Stop when a reader would need the code to decode the line.

#### Code

- Give each decision one function that a reader can check alone.
- Keep one success path that saves state, apart from the failure paths.
- Define each user-visible string once and reuse it.
- Comment the reason and the invariant, never what the line does.
- Use full, searchable names, one per concept across the repository.

#### Proof

- Test each documented command by running it: check effect, exit status and saved state.
- Test each failure together with its recovery command.
- Keep a fake of each outside agent or service, so tests are free and repeatable.
- Record time and tokens per run.
- Judge a text or prompt change on matched cases: same tools, model and effort, one change at a time.
- Reject a change that loses a rule or a known defect, whatever it saves.

#### Trial Record

The five changes were the `--full` base change, the blank answer change, the command help change,
the wording trial and the answer error change.

Also record each mistake of these kinds, though no rule here covers them yet: an escape code that
reached an agent, a defect in one output form only, and a wrong option letter that ran as another
option.

- "Resolve a moving reference, such as `HEAD`, once": `ask -d --full` resolved `HEAD` again after
  `ask -d -b REV`, and sent a different diff or none. The `--full` base change. (first audit)
- "End each error with its cause and the exact command that recovers": the hint named `--full` alone
  and no base, so a caller could not tell which diff the recovery sends. The `--full` base change.
  (first audit)
- "Test each documented command by running it": the first plan held wording checks only, which pass
  while `--full` sends the wrong diff. The `--full` base change. (later)
- "Test each failure together with its recovery command": the old test matched the hint against the
  program's own text, and ran no recovery against a base that differs from `HEAD`. The `--full` base
  change. (later)
- "Check each result before reporting success": `parle` reported a missing or blank answer as
  answered, and `compare` wrote it to a file. The blank answer change. (first audit)
- "Change saved state only after the result reaches the caller": a blank answer to `ask -d` kept the
  diff as reviewed and used up the questions. The blank answer change. (first audit)
- "Check each result before reporting success: ... from the named input": the second reviewer of a
  fallback could pass on the answer that the first one left. The blank answer change. (later)
- "End each error with its cause and the exact command that recovers": the same `compare` command
  cannot recover, since its OUTDIR is no longer empty; the error names a new one. The blank answer
  change. (later)
- "Give each command its own help, `TOOL CMD --help`, that exits 0 and starts nothing":
  `parle ask --help` was a usage error, and `parle help ask` printed the full help. The command help
  change. (first audit)
- "Build the synopsis in help and in usage errors from one source": the `ask` synopsis lacked `--full`
  in both of its copies. The command help change. (first audit)
- No rule here covers it: a plan added a stored file, with its own name, lock and cleanup rules, to
  fix one error line, and the Director dropped it. The plan for the log of a failed call. (later)
- "Judge a text or prompt change on matched cases" helped catch a loss of known defect coverage.
  In the wording trial, the proposal caught the cleanup failure more often but missed a gap in
  a path check that two reviews with the current question found. (later)
- "Test each documented command by running it" exposed a false message. When Codex gave no
  session ID, `parle ask` said the answer stood but discarded it. The answer error change. (first audit)
- "Check each result before reporting success" caught a saved answer that bypassed the blank
  check. `parle answer` printed white space and exited 0. The answer error change. (later)

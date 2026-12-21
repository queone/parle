Review the released config file loader of parle, a Go command that asks a separate reviewer agent for one
read-only review. The user's own words: "models are being released fairly often and I think it would be best to
now move the model/effort pinning to a parle config file."

The loader is internal/consult/settings.go. Its rules are in arch.md under "Callers And Reviewers". consult.go
uses the settings, and cmd/parle/main.go loads them.

Settled, so not findings:
- parle cannot check whether a provider knows a model name. A misspelled one, or one that holds a NUL, fails late.
- A file swapped for a named pipe between the check and the read can hang parle.
- No test proves that a bad file stops parle before its CLI version probe.
- Only ask and compare read the file. No repository file exists by design.

Open question: does the code break any rule in arch.md, and which behavior of the loader does no test in
settings_test.go or main_test.go catch? Give at most five findings by severity, each with file, line and concrete
effect. Then one short paragraph on what you did not check.

# Development Guidelines

Use these durable coding practices.
Use `AGENTS.md`, `development-cycle.md`, and `build-release.md` for workflow, validation, and Package.
Treat sections above `## Project Practices` as govna-maintained canon.
Keep repo-specific practices in `## Project Practices`.

## Identifier Strategy

- Choose a primary key strategy early and document it in `arch.md`
- Prefer surrogate keys for internal identity
- Keep external IDs as indexed attributes
- Maintain an explicit mapping layer between external ID systems.
- Prohibit assumptions that external IDs are interchangeable.

## Schema And Data Migrations

- Treat schema changes as first-class events: version them, document them, test the migration path
- Verify old data compatibility with new schemas.
- Write migration logic for old data.
- Fail explicitly when migration logic is unavailable.
- Audit all foreign key references when a migration changes identity or key structure.

## External Integration Patterns

- Validate external data at the boundary
- Treat upstream shape and completeness as untrusted
- Define and document a clear precedence order when reconciling data from multiple sources.
- Cache external data locally with explicit TTL or versioning
- Never silently serve stale data as fresh

## Generated Artifact Propagation

- Propagate source-of-truth fixes to every template and rendered-example copy in the same change.
- Grep the full repo for the pattern being changed before considering a fix complete
- Treat the template as authoritative when it diverges from rendered output.
- Keep `build.sh` self-contained.
- Do not add sourced production helper modules.

## Error Handling And Validation

- Validate at system boundaries (user input, external APIs, file I/O)
- Trust internal code
- Report explicit errors instead of returning wrong output.
- State the failed condition in user-facing errors.
- Name the affected path or option when available.
- Provide a recovery action when the user can recover.
- Treat static analysis and linting errors as build failures.
- Validate installable-target declarations before compiling or installing them.

## Testing Expectations

- Test every new function and error path in the implementation pass.
- Document every coverage gap caused by out-of-scope mocking infrastructure.
- Label tests that require live systems or manual verification as `[Manual]`

## Dependency And Import Hygiene

- Prefer standard library over external dependencies when the capability is equivalent
- Justify every added dependency.
- Reject convenience alone as dependency justification.
- Keep import paths consistent after renames or reorganizations

## Documentation Alignment

- Ship behavior docs with code.
- Verify every referenced symbol or path.
- Keep `arch.md` limited to built architecture.

## Go Practices

- Add single-line godoc comments to exported functions in shared Go packages.
- Declare a non-empty `const programVersion` string literal in every installable `cmd/<name>/main.go`.
- Validate every `programVersion` declaration through `build.sh` before compiling installable binaries.
- Pin `staticcheck` to the repository-governed version and invoke the pinned installation path directly.
- Bump the `go.mod` `go` directive and the `staticcheck` pin together, after the `staticcheck` release notes name the new Go version.
- Build with the Go toolchain that `go.mod` declares.
- Scan all `.go` and `.go.tmpl` files for stale import paths after a module rename.

## Project Practices

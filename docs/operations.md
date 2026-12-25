# Configuration and maintenance

## Configuration

Use environment variables and the standard library. This application needs one, `ADDR`.

- Read them in `cmd/` only, and pass values to constructors.
- Fail at startup when a required variable is missing.
- Keep them few and flat. Use a full URL instead of host, port and password.
- Do not store JSON or lists in them.
- Business rules are not configuration. They are constants in the domain.
- Give tests their own fixed settings, so that they cannot reach production.

## Commands

Put development tasks in the `Makefile`. Put anything that needs program logic, such as a data backfill, in its own `cmd/<name>`.

## Keeping it maintainable

A new developer should be able to find out:

- how to run and test the project, without asking anyone
- how to add one endpoint, start to end
- which business rules exist, and why the odd ones do
- who to ask

Start with the domain package: if rules are hidden in SQL and handlers, no document will keep up with them.

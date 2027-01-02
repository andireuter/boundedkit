# Shared specifications

Use one Markdown file per feature at `spec/<layer>/v<major>/<feature>.md`.
Give each file a sibling `tests/<feature>.yaml` in the same version directory.
Use lower-case kebab-case names. The contract specifies observable behavior,
including failure, equality and data boundaries. Keep language syntax and
implementation details in the package guides.

Under a level-two heading named **Required cases**, give each case one table
row with a backticked ID in the first column. Use the globally unique form
`<layer>.v<major>.<feature>.<scenario>`. The table is the required inventory.
Store inputs and expected outputs only in the matching fixture.

Fixtures are UTF-8 YAML written as strict JSON. Use a single object with a
nonempty `cases` array. Every case has a unique `id` and an `operation`
defined by the contract. No comments, aliases, optional tests or skip flags.
For generated values check the library's behavior, such as restoring an ID.
Use only portable JSON values. Keep mocks and adapters in each language.

Run `bun scripts/parity.ts` at the repository root. The checker discovers
contracts and fixtures, checks the table against the data, runs Bun, Swift
and Go tests and compares each execution report with the required IDs. Changing
a case requires reviewing both the contract and its test data. Extend all three
native adapters before declaring parity. Keep previous versions available
when introducing incompatible behavior.

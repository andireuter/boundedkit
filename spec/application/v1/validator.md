# Validator v1

A validator checks one typed input synchronously. A successful check has
no payload. A rejected input returns a typed error. Validation observes
the input without transforming it. Unexpected exceptions are outside the
contract. A validator can be used alone or in a validation decorator.

`check` tests an inclusive lower limit. Expect void success if `input`
is at least `minimum`, otherwise check the supplied failure message.

## Required cases

| Case | Behavior |
| --- | --- |
| `application.v1.validator.above` | Accept an input exceeding the limit |
| `application.v1.validator.boundary` | Include the boundary |
| `application.v1.validator.below` | Return a typed error |

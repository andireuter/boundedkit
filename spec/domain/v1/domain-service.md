# DomainService v1

A domain service expresses a business operation that belongs to no single
entity or value object. Define a named operation and typed inputs and
outputs in the bounded context. No base interface or lifecycle is required.

The test service computes throughput in items per minute. For `estimate`
divide `items` by `minutes`, returning zero for negative counts or
nonpositive durations. Both calls on the same inputs must give `rate`.
These rules only describe the test service.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.domain-service.unit` | Preserve a count over one minute |
| `domain.v1.domain-service.partial` | Keep fractional rates |
| `domain.v1.domain-service.no-time` | Handle zero duration |
| `domain.v1.domain-service.negative-time` | Handle negative duration |
| `domain.v1.domain-service.negative-count` | Handle negative counts |

---
name: api-test-authoring
description: Use this skill when writing or reviewing tests for client-go API methods, JSON decoding, or request/response handling
---

# Test Authoring for API Methods

Follow `AGENTS.md` (Test Patterns, Test Scenarios and Coverage) for the full
rules. The points below are the ones reviewers repeatedly flagged.

## Prefer single tests to table driven tests

When creating tests, heavily de-priritize the use of table driven tests unless
explicitly told to use them. Even if told to use them, only do so when the test
check is simple, and there are 5 or more test cases that execute through the
test check.

## Keep Case Tables in the Test Function

Do not hide a case table inside a shared test helper. Helpers are limited to
server setup and request recording. Each test function defines its own table,
so a reader can see every input and expected result without jumping to a helper.

## Exercise the New Field

Decode into the type that actually owns the new field. If a sibling type has a
field with the same name, a test against the sibling passes without the change.
Remove the new field manually and confirm the test would fail.

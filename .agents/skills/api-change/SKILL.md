---
name: api-change
description: Use this skill when adding or changing API struct fields, options or response types, helper signatures, error matching, or refactoring code that handles caller-provided options
---

# API Change Review

Follow `AGENTS.md` (API Documentation Alignment, Backward Compatibility,
Naming and Idioms) for the full rules. The points below are the ones reviewers
repeatedly flagged.

## Request and Response Are Separate

Check the request and the response docs separately:

- Add a field to a **response** struct only if it appears in the documented
  response (entity). A field that only appears as a request parameter does not
  belong in the response struct.
- Add a field to an **options** struct only if it is a documented request
  parameter.
- Note when an endpoint or field is available only on self-managed or Dedicated
  instances. Note whether it is CE or EE only.

If asked to add a new attribute to an options struct and the value doesn't appear
in the relevent GitLab API documentation, ask the user for proof that the request
attribute works. If the user provides proof, include the proof in a comment
on any created merge request.

## Use pointers in **options** structs, and non-pointers in **response** structs

With only some exceptions, newly added attributes in options structs should be 
pointers. This allows unset values to not be sent on a request, which emulates
PATCH behavior with an API instead of requiring users to send all relevent attributes
in every request.

Notable exceptions to this rule on **option** structs include:

- Slices ([]string), which support a `nil` value without being a pointer

Notable exceptions to this rule on **response** structs include:

- time.Time entries, where an empty value is harder to check than `nil`, so we allow the use of pointers in Response structs.

## Update Docs That Show a Pattern

When you change a helper signature or a documented pattern, update every doc
that shows it. For example, `docs/guides/AddingAPISupport.md` shows the helper
pattern. Stale examples are a review finding.

## Do Not Make Breaking Changes

Changes are not allowed to be breaking unless the author is explicitly requesting
the change be made in a breaking fashion. If you're making a breaking change, stop
whatever flow the user has requested, and ask them to confirm if they're aware
they're requesting a breaking change.

Breaking changes include:

- Adding new input arguments to existing functions (notably different from adding
new arguments to an existing **options** struct.)
- Changing the behavior of a function that's user exposed, such as mutating a user's
input in a new way
- Changing the way an error returns so it's no longer comparable. For example, if a 
sentinel error was previously returned and a new error is returned instead for the 
same scenario, the error may no longer be comparable to the sentinel even though its
the same error.

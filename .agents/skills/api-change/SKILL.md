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
- Values where zero is meaningful and must be told apart from "not returned"
  or "not selected", such as a lock version that is passed back in an update.
  Use a pointer so an unrequested value is `nil`, and match sibling types
  (for example `WorkItemREST.LockVersion`).

## GitLab Version Compatibility

Support the previous major GitLab release and later. Check when the field or
argument was added in GitLab. GraphQL fails on selected fields the server does
not know, so do not add a too-new field to a default selection set or shared
template (for example `workItemTemplate`), since list, get, create and update
all break on older servers. Make it opt-in (for example `RequiredFields`) or
limit the change to REST. Send new request arguments only when set.

## Siblings and Indirect Callers

When fixing a bug in a struct tag, encoder or helper, search for sibling
fields with the same pattern (for example other slice options that need the
`brackets` tag) and fix them or list them as a follow-up. In the behavior
change table of the MR description, include indirect callers of a shared
helper (for example `ImportFromFile` through the upload encoder).

## Update Docs That Show a Pattern

When you change a helper signature or a documented pattern, update every doc
that shows it. For example, `docs/guides/AddingAPISupport.md` shows the helper
pattern. Stale examples are a review finding.

## Replacing a Method or Field

When a change adds a new method or field that supersedes an existing one,
do not remove or re-sign the old one. In the same MR:

- Add the replacement, and make sure it is usable immediately.
- Mark the old one `Deprecated:` on both the interface and the method, name the
  replacement, and state the major version that merges them.
- Leave the merge for a separate issue or MR targeting the next major release.

## GraphQL Doc Links

Use the specific reference page for GraphQL links (`reference/mutations/`,
`reference/objects/`, `reference/enums/`), not the `reference/#anchor` index.
Keep links in the touched file consistent with that style.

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

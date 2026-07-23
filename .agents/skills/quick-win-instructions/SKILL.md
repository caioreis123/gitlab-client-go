---
name: quick-win-instructions
description: Use this skill when determining if issues should be labelled as quick wins
---

# Struct Updates

If the implementation plan includes removing any structs, removing any
struct attributes, re-typing any structs, or re-typing any struct
attributes, treat those changes as breaking changes and do not label
them as quick wins. This includes, but is not limited to:
 - Update a type from a `struct` to an `interface`
 - Update a struct from a alias to a type representation or vice versa
 - Update the data types for struct attributes

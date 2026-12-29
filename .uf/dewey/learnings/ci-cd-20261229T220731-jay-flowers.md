---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-29T22:07:31Z
identity: ci-cd-20261229T220731-jay-flowers
tier: draft
as_of: "vibe-check@46f70671c46e4388372ef5be7983e13b3934e2b2"
---

When a review sandbox cannot reach the upstream API to verify a reusable-workflow pin's SHA-to-tag mapping and no other merged pin in the repo pins the same target version, the PR head's own CI run is the next-best corroboration: a green dispatch of the called workflow at the new SHA (e.g. vibe-check's scope job and the downstream jobs that need it) proves the SHA resolves on the upstream repository, though only the authoring-time verification in the PR body can confirm the tag label. Corroboration ladder for pin bumps: (1) other merged pins of the same workflow, (2) successful dispatch at the PR head, (3) the PR body's assertion of authoring-time tag dereference.

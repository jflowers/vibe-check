---
tag: diff-gate
author: jay-flowers
category: gotcha
created_at: 2026-12-27T23:12:12Z
identity: diff-gate-20261227T231212-jay-flowers
tier: draft
as_of: "vibe-check@30625362705ee8dc4630d39eef1bc01453d3a921"
---

In vibe-check's diff gate, the move/rename exemption is applied after the absolute new-package LCOM gate and is independent of the MaxNewPackageLCOM value: newPackageFails returns false for any paired package whose LCOM4 grew less than MaxLCOMDelta over its removed counterpart, even at --max-new-package-lcom 0. Tightening the absolute threshold to zero blocks only UNPAIRED new packages; a paired move/rename with small LCOM4 growth keeps its exemption at every threshold value. Spec or design prose claiming "zero fails every new package" overstates — the exemption always wins for moves whose growth stays under the LCOM delta gate.

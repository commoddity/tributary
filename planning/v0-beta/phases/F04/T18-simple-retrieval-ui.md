# T18 — Add the Simple Retrieval UI, colour and setup panel

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T17
**Next**: T19
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: Simple Retrieval appears in the UI to the right of Build a Timeline with its
own colour, its own setup panel without "Include specific sources", and renders the
intro plus Books and/or Articles lists with links and interactive citations.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] Simple Retrieval is fourth in `METHOD_ORDER` (right of Build a Timeline) with
      its own hue token in `style.css` and `METHOD_HUES`.
- [ ] Example-question segments include simple-retrieval; redraw on repeat click
      still works.
- [ ] The simple-retrieval setup panel keeps method, media types and news outlets
      and excludes "Include specific sources" and the timeline date range.
- [ ] The answer renders an intro plus Books and/or Articles bulleted lists (only a
      present kind is shown), each item with a title link, explanation and citations;
      links open the reader view and canonical URL, citation markers are interactive.
- [ ] UI tests cover placement, colour, panel controls, example segments and answer
      rendering; no paid API call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Uses existing reader route and citation components.

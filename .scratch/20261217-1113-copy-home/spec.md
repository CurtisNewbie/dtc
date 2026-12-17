# Copy Home Option

**Status:** done

## Problem Statement

When the owner wants a second Home Option that uses the same Absolute Path and Extra Prompt as an
existing one, the owner has to retype both fields in the Add Home dialog and risk an inconsistent
copy.

## Solution

Every active Home Option row in the Homes table gets a Copy action. Copy opens the existing Add Home
dialog with Name blank and focused, and with Absolute Path and Extra Prompt copied from the source
row. The owner types a new Name and saves; the new Home Option is created through the existing
create flow and can then be edited or deleted as usual. The source row is unchanged.

## Repos

- dtc — base `main`

## User Stories

1. As the owner, I want a Copy action on every active Home Option row, so that I can create a similar Home Option without retyping its shared fields.
2. As the owner, I want Copy placed first in the row Actions before Edit and Delete, so that the actions stay in a predictable order.
3. As the owner, I want Copy to open the Add Home dialog with Name blank and focused, so that I must supply a distinct name for the new Home Option.
4. As the owner, I want Copy to prefill Absolute Path and Extra Prompt from the source row, so that the fields shared by the copy and the source are not retyped.
5. As the owner, I want a copied Home Option with empty optional fields to open with those fields empty, so that copying a minimal Home Option works without errors.
6. As the owner, I want the Add Home dialog title and primary action label to stay in Add mode when opened from Copy, so that I know I am creating a new Home Option rather than editing the source.
7. As the owner, I want Save to validate the new Name with the existing Home Option rules, so that a blank, overlong or duplicate name is rejected the same way as in Add Home.
8. As the owner, I want a successful Copy save to refresh the Homes list to page 1 and reload the Home filter choices, so that the new Home Option appears immediately and is available in filters.
9. As the owner, I want Cancel or closing the dialog to discard the copy without creating anything, so that an abandoned copy has no effect.
10. As the owner, I want a saved copy to be an independent Home Option, so that editing or deleting it never changes the source row.
11. As the owner, I want the Copy button disabled while a Home Option request is pending, so that repeated clicks cannot create duplicate requests.
12. As the owner, I want the existing Edit and Delete actions to keep their current behavior, so that Copy only adds a new entry point to the existing create flow.

## Implementation Decisions

- Copy is frontend-only. It reuses the existing Home Option create endpoint and Add Home dialog;
  there is no new endpoint, request field, storage column or migration.
- Copy opens the Add Home dialog in Add mode: title `Add Home`, save button `Add`, Name blank and
  focused, Absolute Path and Extra Prompt taken from the source row.
- The copy prefill is derived from the source entry with a pure frontend logic helper: Name is
  always empty, and Absolute Path and Extra Prompt are normalized to the source strings or empty
  strings when missing or not strings.
- Saving the copied dialog runs the same submit path as Add Home, including trimming, client-side
  pending guard, server validation error display inside the dialog, refresh of the Homes list to
  page 1 and reload of the Home filter choices.
- The row Actions order is `Copy`, `Edit`, `Delete` on every active Home Option row. The existing
  pending-state disable logic covers all row action buttons, including Copy.

## Testing Decisions

- A good test checks user-visible behavior and pure logic contracts, not internal DOM structure or
  implementation details.
- Prefill decisions are tested at the existing pure frontend logic seam: the copy helper returns an
  empty Name and the source row's Absolute Path and Extra Prompt, with missing or non-string values
  becoming empty strings. Prior art is the existing Home Option pure logic tests.
- The existing project check script remains the verification gate: it compiles and tests the Go
  code, checks the generated API has no drift, validates the inline frontend script syntax and input
  attributes, and runs the pure frontend logic tests.
- The dialog wiring, button order and click-to-open behavior need a DOM or browser check because
  pure logic tests cannot observe them; browser verification runs only if the user confirms opening
  one.

## Required Skills

None beyond `AGENTS.md` and the repo's `miso` requirement.

## Contracts

### Data

No schema change. Copy creates an ordinary Home Option through the existing create contract:

| Field | Type | Nullable | Default | Rule |
|---|---|---|---|---|
| `recordId` | string | no | server-generated | primary key; one row per id |
| `name` | string | no | none | trimmed; required; at most 512 runes; unique among active Home Options ignoring case |
| `absolutePath` | string | no | `''` | trimmed; optional; copied from source row by Copy |
| `extraPrompt` | string | no | `''` | trimmed; optional; copied from source row by Copy |
| `deleted` | bool | no | `false` | active rows only appear in the Homes list |
| `createdAt` | timestamp | no | server time | assigned at creation |
| `updatedAt` | timestamp | no | server time | assigned at creation and update |

Cardinality: one row per `recordId`; an unbounded number of active Home Options may share the same
`absolutePath` and `extraPrompt`; active `name` values are unique ignoring case.

### Interfaces

Existing `POST /home-option/create` is unchanged.

| Field | Type | Required | Notes |
|---|---|---|---|
| `name` | string | yes | trimmed; non-blank; at most 512 runes; must not match an active Home Option ignoring case |
| `absolutePath` | string | no | trimmed; omitted or blank becomes empty |
| `extraPrompt` | string | no | trimmed; omitted or blank becomes empty |

Failure code: `VALIDATION_FAILED` for blank name, name longer than 512 runes, or duplicate active
name. Success returns the created Home Option entry with its generated `id`, timestamps and trimmed
fields.

No new interface is added. Copy sends the same payload shape as Add Home and receives the same
response and failure codes.

### Config

N/A — no config change. The name length limit used by the dialog still comes from the existing
Home Option list response, and the existing create flow enforces it.

## Invariants

- Copy never writes anything until the copied dialog is saved.
- A saved copy is an independent Home Option row; later edits or deletion of either row never change
  the other.
- Every active Home Option row shows actions in the order Copy, Edit, Delete.
- While a Home Option request is pending, all Home Option row action buttons, including Copy, are
  disabled.
- The source Home Option is never modified by Copy.

## States and failure

The Home Option dialog's Add and Edit states are unchanged. Copy always opens the Add state with a
blank Name and prefilled optional fields. Save failure from validation or the network leaves the
dialog open with its error message shown and no row created. Cancel or closing the dialog returns
to the list with no write. Success closes the dialog, refreshes the list at page 1 and reloads the
Home filter choices. No new state or failure code is added.

## Boundaries

No external system is involved. The existing Home Option creation layer owns validation, the write
lock, uniqueness check and insert, in that order. The frontend only prefills the dialog and calls
the existing create endpoint; it holds no authoritative state or cache.

## Acceptance Criteria

- [x] Every active Home Option row shows actions in the order Copy, Edit, Delete.
- [x] Clicking Copy opens the Add Home dialog with Name empty and focused, and Absolute Path and Extra Prompt set to the source row's values.
- [x] The copied dialog uses Add mode: title `Add Home` and primary button `Add`.
- [x] Saving the copied dialog creates a new Home Option through the existing create endpoint, shows its validation errors in the dialog on failure, and refreshes the Homes list to page 1 and the Home filter choices on success.
- [x] Cancel or closing the copied dialog creates nothing.
- [x] All Home Option row action buttons, including Copy, are disabled while a Home Option request is pending.
- [x] The pure frontend logic tests cover the copy prefill helper, including missing or non-string source fields.
- [x] The project check script passes.

## Out of Scope

- Backend, API or schema changes.
- Automatic name generation or name suggestions for copies.
- Copying created or updated timestamps or the source record id.
- Batch or multi-row copy.
- Changing Edit, Delete or Add Home behavior.
- Copying Home values from Tickets.

## Further Notes

The shipped Home Options spec stays frozen and untouched; this change owns its own record under
`.scratch/`.

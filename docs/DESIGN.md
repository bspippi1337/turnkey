# DESIGN: stressless

## North Star
Make the first successful API call feel inevitable.

## Magic rules (in order)
1. Value before config.
2. Guess, then show receipts (`--explain`).
3. Errors assume good intent and give fix hints.
4. Defaults should be useful, overrides should be possible.

## Termux-first
It must run comfortably on-device, but nothing is “Termux only”.
If it runs on Android, it should run everywhere.

## Non-goals (for now)
- Infinite flags.
- Full Postman replacement.
- Enterprise auth labyrinths out of the gate.

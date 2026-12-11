# Accessibility

yagit's target is [WCAG 2.1](https://www.w3.org/TR/WCAG21/) at levels A and
AA. It is a target the project tests toward, not a statement of conformance.
The evidence is an automated scan. yagit has not been audited by a third
party, and an automated scan can only decide some of the success criteria:
whether a screen reader reads a screen in an order that makes sense, or
whether an error message is understandable, takes a person to judge.

## What is checked automatically

`./do test e2e` runs axe-core's rules tagged WCAG 2.0 and 2.1, levels A and AA,
in Chromium, and fails the suite if any of them reports a violation on the
screens it scans: the design system in both themes and with a dialog or a row
menu open; the workbench; the changes view; the conflict view; an open
comparison; a populated stash panel; and the dialogs for adding a repository,
ignoring a file, a repository's identity, the preferences and an interactive
rebase plan. A screen or a state outside that list is not scanned.

Colour contrast is measured twice, because the two instruments answer
different questions. `./do test web` reads the declarations in
`web/src/design/tokens.css` and fails below 4.5:1 for every ink on every
surface and every status colour on every base surface — including the pairings
no screen draws yet. `./do test e2e` measures the composite a person actually
sees, on the screens listed above. Dark is the default theme; light is checked
as strictly.

## What is not

Three limits on that, written down rather than left to be rediscovered.

**One rule is switched off.** The scan disables axe's
`label-content-name-mismatch`, which is success criterion 2.5.3, Label in
Name, at level A: a control's accessible name should contain the text drawn on
it, so that somebody driving the interface by voice can say what they see.
Several controls here draw text their name deliberately leaves out — a diff
line is a button that shows two gutter numbers before the code, a change row
shows a one-letter status mark before the path — and the rule cannot tell that
from a genuine mismatch. Whether those controls meet 2.5.3 is therefore
undecided and untested, not passed. `web/e2e/accessibility.ts` holds the
argument and what switching the rule on would take.

**One pairing is under the floor today.** In the light theme the status
colours — file marks, ref badges, author chips — over a hovered or selected
row reach 3.76:1 at best, short of the 4.5:1 that criterion 1.4.3, Contrast
(Minimum), asks of ordinary text.
Closing it means re-deriving every solid status against a highlighted row
rather than against the page, which is a repaint of a whole palette and wants
an eye on it; the argument sits in `tokens.css` beside the values.

**axe's third answer is not read.** *Incomplete* is not green: a ground axe
cannot resolve — a translucent `bg-<token>/<n>`, of which this interface has
many — is reported as unmeasured rather than as a violation, and the scan
asserts only on violations. `web/e2e/accessibility.ts` says what closing that
would take.

## The rest

`prefers-reduced-motion` is honoured in `web/src/design/base.css`.

The linter's JSX accessibility rules are deliberately not what this rests on,
and they are not enabled. A rule that reads JSX leaves a silent hole: a missing
accessible name that comes from a runtime prop, a contrast ratio, or a focus
order is invisible to it — and is precisely what axe measures.

yagit is a local web UI served by a daemon. There is no mobile app and no
separate marketing site to keep in sync.

## Reporting

Use the
[accessibility issue template](https://github.com/ngsanogo/yagit/issues/new?template=accessibility.yml).
It asks for the assistive technology, the OS, the browser and a severity,
because a generic bug report does not. The `accessibility` label is applied
for you.

A blocker — cannot complete a core task — is triaged ahead of a contrast
tweak. A workaround, when there is one, will be written on the issue.

## What a pull request that changes the UI must do

The pull request template asks four questions. They are the definition of
done for a UI change, not optional extras:

- Keyboard navigation works end-to-end. A long list is one tab stop and not a
  thousand: the commit list and the change list each hold a single roving tab
  stop and are walked with the arrow keys, plus Home and End — and PageUp and
  PageDown in the commit list, where a page is a viewport less one row so the
  row you left stays on screen. Focus moves; Enter or Space selects, because
  selecting on each press would fetch a commit or a diff per keystroke. A list
  added later is expected to behave the same way.
- Focus states are visible and logical
- Colour is not the only way to convey meaning
- Reduced motion is respected if you added animation

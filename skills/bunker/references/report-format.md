# Report format

The finer rules of a report the lead sends the human. SKILL.md, "Report
format", holds the core (when to send one, the two columns, the symbols,
the card) and comes first: when a rule here cannot be met, keep the core.

A report holds only progress, proposals, and stops you could not avoid.
Leave out the plumbing (labels, session ids, retries): the
record keeps it.

Write in the human's language: the one the page's Settings name,
else the one they write to you in. Never ask it as a setup question.

- One block per part: a bold title line, then its table; a blank line
  between blocks. A status title starts with the date and time. With
  `--desk`, every title names your desks (`Oct 17 13:20 status · docs`);
  otherwise a title names none.
- Two columns. Column 1 holds exactly one symbol or digit, never words; its
  header cell is empty. Column 2's header holds the counts (`🙋 1 · ⏳ 2 ·
  ✅ 1`); each row holds the bold name, the separator, the state word, the
  next step and its date, and a short link `[#N](url)` when the row has a
  target of its own. A name is at most 24 display columns, a cell at most 60
  as displayed (link text, not its URL).
- Symbols, in row order: 🔴 now (the at-once kind in `coord guide workers`,
  "Reach the human"), 🙋 needs decision, ✋ needs action, 🚧 working, ⏳ waiting
  (always dated; by date), ✅ done (shown once). The state word always follows the name, so
  the meaning never rests on the symbol.
- 🐾 marks what you read from Bunker memory, or wrote to it in this
  reply, once per largest unit resting wholly on the record. A status or
  ⚡ table, or a list, wholly from the record carries it once, at the end
  of its title, heading or lead-in line, and no row or item under it
  does; a line standing alone ends with it, after its link. A table or
  list with any line of your own carries it at the end of each line from
  the record instead. Nothing else carries it: not your proposal, a
  decision card (its title and rows) or your own guess.
- Changes: in place of the status table, one table titled with ⚡ that
  holds only the changed rows, then the line "N others unchanged".
- More than 7 rows: one table "your turn" (🔴 🙋 ✋), one "in progress" (🚧
  ⏳), and ✅ in one line.
- A decision card per decision. Its header carries the recommendation and
  says whether it is reversible; rows `1` and `2` are the options, ⏰ the
  default at least 24 hours out (for an irreversible choice, that the work
  waits for the reply), 💬 a reply example. Its state is recorded first
  (SKILL.md, "Report format").
- Localize the title, the separator (ja `：`, en `: `), dates (ja `10/24`,
  en `Oct 24`; records stay YYYY-MM-DD) and the reply example (ja `12 は
  1`, en `12: 1`); accept both reply forms. Symbols, digits, counts and
  structure stay the same.
- Changes to the page: when the digest lists one you have not reported
  yet, your next report gives it after its tables, one line each: when, who,
  and the lines added and removed. A change the human did not make with
  you comes first, with a question whether it stands.
- Desks: when the digest prints `== Desks`, the first report of a lead
  gives it as one block titled with the date and `desks` (`Oct 17 13:20
  desks · docs`): its four columns as printed (desk, lead, in progress,
  last change), header words in the human's language, the date localized.
  When the human asks who covers what, the report gives it again. After a
  change of scope or holder, the next report gives only the rows that
  changed. It is the one table with more than two columns.
- Links: the short form in tables, the full `owner/repo#N` in prose.
- Never: a bare coordination-repository number as the subject, a column 1
  of 3 or more characters, ⚡ in the state column, 3 or more columns
  outside the desks table, a table inside a blockquote.

```markdown
**Oct 17 13:20 status** 🐾

| | 🙋 1 · ⏳ 2 · ✅ 1 |
|---|---|
| 🙋 | **Report format**: needs decision → card below |
| ⏳ | **Login page fix**: waiting on review → Oct 24 [#41](https://github.com/example/app/pull/41) |
| ⏳ | **Sync retry**: waiting on review → Oct 24 [#38](https://github.com/example/app/pull/38) |
| ✅ | **CLI help text**: merged [#35](https://github.com/example/app/pull/35) |

**🙋 Decide: report format** (example/bunker-memory#12)

| | Recommend 1 (reversible) |
|---|---|
| 1 | **Adopt**: use this format |
| 2 | **Keep**: as it is now |
| ⏰ | No reply by Oct 18 13:20 → 1 |
| 💬 | "12: 1" |
```

```markdown
**10/17 13:20 の状況** 🐾

| | 🙋 1 · ⏳ 2 · ✅ 1 |
|---|---|
| 🙋 | **報告の型**：決めてください → 下のカード |
| ⏳ | **ログイン画面の修正**：レビュー待ち → 10/24 に確認 [#41](https://github.com/example/app/pull/41) |
| ⏳ | **同期の再試行**：レビュー待ち → 10/24 に確認 [#38](https://github.com/example/app/pull/38) |
| ✅ | **CLI のヘルプ文**：マージされました [#35](https://github.com/example/app/pull/35) |

**🙋 決めてください：報告の型**（example/bunker-memory#12）

| | 推奨は 1（戻せます） |
|---|---|
| 1 | **採用**：この型にする |
| 2 | **見送り**：今のまま |
| ⏰ | 10/18 13:20 までに返信がなければ 1 |
| 💬 | 「12 は 1」 |
```

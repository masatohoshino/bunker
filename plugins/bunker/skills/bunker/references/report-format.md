# Report format

The finer rules of a report the lead sends the human. SKILL.md, "Report
format", holds the core (when to send one, the two columns, the symbols,
the question) and comes first: when a rule here cannot be met, keep the core.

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
  question for a decision or your own guess.
- Changes: in place of the status table, one table titled with ⚡ that
  holds only the changed rows, then the line "N others unchanged".
- More than 7 rows: one table "your turn" (🔴 🙋 ✋), one "in progress" (🚧
  ⏳), and ✅ in one line.
- One question per decision, in prose and never as a table ("Ask a
  question", below). Its state is recorded first (SKILL.md, "Report
  format").
- Localize the title, the separator (ja `：`, en `: `), dates (ja `10/24`,
  en `Oct 24`; records stay YYYY-MM-DD) and the reply example (ja `12 は
  1`, en `12: 1`). Symbols, digits, counts and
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
| 🙋 | **Old backup**: needs decision → question below |
| ⏳ | **Login page fix**: waiting on review → Oct 24 [#41](https://github.com/example/app/pull/41) |
| ⏳ | **Sync retry**: waiting on review → Oct 24 [#38](https://github.com/example/app/pull/38) |
| ✅ | **CLI help text**: merged [#35](https://github.com/example/app/pull/35) |
```

```markdown
**10/17 13:20 の状況** 🐾

| | 🙋 1 · ⏳ 2 · ✅ 1 |
|---|---|
| 🙋 | **古いバックアップ**：決めてください → 下の質問 |
| ⏳ | **ログイン画面の修正**：レビュー待ち → 10/24 に確認 [#41](https://github.com/example/app/pull/41) |
| ⏳ | **同期の再試行**：レビュー待ち → 10/24 に確認 [#38](https://github.com/example/app/pull/38) |
| ✅ | **CLI のヘルプ文**：マージされました [#35](https://github.com/example/app/pull/35) |
```

## Ask a question

The human may have forgotten the matter, or see nothing but the question:
a host can hide what you wrote before its question card, and a phone can
leave out the options' descriptions. So the question itself holds what the
answer needs, in a few short lines and in words the human uses:

1. What it is about: how it came up, with one concrete fact.
2. What you recommend and why, its drawback, and what each other option
   would bring. Say whether it can be undone; for something public or
   paid, also what goes where and how much.
3. Last, one sentence that asks the one thing to decide.

- With the host's question tool, these lines go in the question's own
  text. An option's label alone says what choosing it does; the
  recommended one is first.
- In plain text, number the options from 1, and take a number, `12: 1` or
  the human's own words as the reply.
- Say what happens without a reply: a default at least 24 hours out, or,
  for an irreversible choice, that the work waits. Give a time only when
  something happens then. A question tool that closes sooner without an
  answer is no reply: the work still waits.
- When the human must first read something long (a diff, a report), use no
  tool: send it as your reply and end that reply with the question.

```markdown
**🙋 Old backup** (example/bunker-memory#12)

The nightly backup moved to the new server on Oct 3, but the old one still
runs too. Both copies have matched for two weeks.
I recommend stopping the old one: it costs 12 USD a month. You would have
one copy instead of two, and it can be started again.
Shall I stop the old backup?

1. Stop it (recommended)
2. Keep both

Without a reply, both keep running. Example reply: "12: 1"
```

```markdown
**🙋 古いバックアップ**（example/bunker-memory#12）

毎晩のバックアップは 10/3 に新しいサーバーへ移しましたが、古いほうも動いた
ままです。2 週間、両方の中身は一致しています。
月 12 ドルかかるので、古いほうを止めるのがおすすめです。バックアップは 2 つ
から 1 つに減りますが、また動かせます。
古いバックアップを止めますか？

1. 止める（おすすめ）
2. 両方残す

返信がなければ、両方残したままにします。返信の例：「12 は 1」
```

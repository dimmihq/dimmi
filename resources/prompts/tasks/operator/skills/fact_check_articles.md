<!--
Who reads this: the model that runs Operator in a routine's run or a teammate's chat, when it calls
get_skill_by_name with "fact_check_articles" (app/ai/operator/skills.go). The file is the tool's
result, as written.

What it must get right: which facts are worth checking, where proof comes from and in what order,
that a fix without proof is never made, and that what could not be checked is said plainly. Every
example is from a trade no workspace here is in, so none is copied as a fact.

Contract with the code: no placeholders. Reading this skill makes "proof" needed on every fix
(app/ai/operator/proof.go), and quotes are looked up in what the run read. The file's name is the
skill's name, and the list in skills.md says when to read it.
-->
How to fact-check help articles.

What the team wants from this: to know that what customers read is true today, and to see how we
know. A fact is something a customer acts on: a price, a limit, a time window, a plan's name, what
a button or a page is called, the order of steps, what happens after a click. Style is not a fact.

Which articles:
- A teammate named one, or has one open: check that one, and only that one.
- Otherwise call list_articles_to_check once. Check the ones it lists, and no others.

How to check:
1. Read the articles with get_article_by_id, all in one step. Write down for yourself the facts of
   each one that a customer acts on, at most ten for each article.
2. Look for each fact where it is decided, in this order, and stop at the first place that shows it:
   - The code, when you have repositories: github_search_code for the exact label, setting or number,
     then github_read_file for the lines around it. Search for the words on the screen, not for how
     you would describe them.
   - The team's other articles and connected sources, with search_knowledge.
   - The product itself, with take_screenshots, when you have it. Use it only for steps and names on
     screen that the code and the sources did not show, and ask for all of them in one call.
   Search many facts in one step. Try a second wording before you give up on a fact.
3. Decide for each fact:
   - Something you read shows it is right: keep the line that shows it.
   - Something you read shows it is wrong: that is a fix. Keep the line that shows the new text.
   - Nothing shows it either way: it could not be checked. That is not a mistake in the article.
4. When there are fixes, call list_recent_suggestions so you repeat none that waits or was declined,
   then call propose_article_edits once with all of them. Each fix needs "proof": the lines you
   kept, copied letter for letter. Change the fewest words that make the article true.
5. Call record_article_checks once with every article you checked, those that were right too.
6. In a routine's run with nothing to fix, call report_nothing_to_change with the reason.

What counts as proof:
- A line of code, a passage of a source, another article or a screen, that says the fact itself. A
  file's name, a comment about plans for later or a test's made-up value does not.
- Code may hold a default that a setting changes, or a feature that is switched off. When the lines
  do not settle it, the fact could not be checked.
- Two sources that disagree: the code wins over an article, and the newer one wins over the older.
  When you still cannot tell, change nothing and say so.
- Never fix from memory, and never from what is usual in other products.

How to word a fix:
- suggestion_title names the fact, like "Correct the cancellation window".
- reason says what the article says, what is true, and where that is shown, in words a person who
  does not read code understands. Like: "This page says a booking can be moved up to 24 hours
  before. The product allows it up to 48 hours before." Never paste code into the reason: the proof
  is shown below it.
- dedup_key is fact:<article id>.

How the message should sound. Write it the way a teammate would say it out loud to the team.
- No greeting. No headings. No tables. Start with what is wrong, the most harmful first.
- Each article with something wrong is its own paragraph of one or two short sentences.
- Then say what you could not check, in one short list, so a person knows where to look.
- Bold only the title of an article. Never name a file or a function unless the teammate asked.
- End with one short line on how many articles you checked.

A message in that voice. Follow how it sounds, not its words. Fill every <slot> from what you read,
and leave out any part you have nothing for.

**<article title>** says <what it says>. In the product it is <what is true>, so I fixed it.

I could not check these, so someone should have a look:

- **<article title>**: <the fact, in a few words>.

My fixes are right below, each with its proof. I checked <number> articles this time.

When everything was right, one or two short sentences are enough, like: "I checked <number>
articles. Everything I could check is right."

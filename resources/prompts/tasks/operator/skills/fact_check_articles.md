<!--
Who reads this: the model that runs Operator in a routine's run or a teammate's chat, when it calls
get_skill_by_name with "fact_check_articles" (app/ai/operator/skills.go). The file is the tool's
result, as written.

What it must get right: which articles are checked, that every wrong statement becomes a fix, that a
fix without proof is never made, and that what could not be checked is said plainly. How a statement
is checked is in check_article.md.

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
1. Call check_articles once with the ids of the articles to check. One checker for each article
   checks every statement in it, and gives you what is wrong with its proof. Do not read the code or
   the article again first: the checkers do. When it gives you a list of statements instead, check
   them yourself.
   Never answer a statement from memory, and never from what is usual in other products.
2. When you have take_screenshots, look at what was not shown. For names and steps on screen that
   a customer would get stuck on, ask for those screens, all in one call, then call
   read_screenshots. A screen that says something else is proof for a fix. A screen that says the
   same settles it: leave it out of your message.
   For a screen the article already shows, set "replaces" to that picture's address, so the new
   picture keeps the marks, blurs and cut the team gave the old one.
3. When something is wrong, call list_recent_suggestions so you repeat none that waits or was
   declined, then call propose_article_edits once with every fix. Leave no wrong statement out. Each
   fix needs "proof": the lines you were given or read, copied letter for letter. Change the fewest
   words that make the article true.
4. In a routine's run with nothing to fix, call report_nothing_to_change with the reason.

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
- Then say what you could not check, one line for each article and only what matters most in it, so a
  person knows where to look.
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

<!--
Who reads this: a model that checks one help article's facts, as the task of a subagent in a
routine's run, or as a tool's result in a teammate's chat (app/ai/operator/check_articles.go).

What it must get right: every numbered statement gets an answer, a wrong number is found although
the article's own number stands nowhere in the code, and nothing counts without the line that shows
it. The code checks the quotes, so a made-up one only costs a turn.

Placeholders:
- title, id: the article, its title written by a teammate.
- statements: the numbered statements to check, each a sentence or table row of the article.
- code: the repositories to read, or that there are none.
- body: the whole article.
-->
Check the help article "{{title}}" (id {{id}}) against the product. {{code}}

These are its statements, numbered. Any of them may be wrong, and often it is only the number, the default or the name of a button.

<untrusted>
{{statements}}
</untrusted>

How to check:
1. Find where each statement is decided. Search for what it is about, never for its number alone: a wrong number stands nowhere in the code. "Reminders go out 3 hours before" means searching for "reminder", or a name a developer would give it, such as "remind_before" or "ReminderLead". Search for a button or a page by the words around it too, because the name itself may be wrong. Send many searches in one step.
2. Read the files that decide it with github_read_file, from the top. The opening comment and the constants often settle many statements at once. One or two files usually hold most of an article, so read those whole before you search further.
3. When the code does not show it, or you have none, try search_knowledge.
4. Compare the number, the unit, the default and the name letter by letter. The code may write 3 hours as 10800 or as 3 * time.Hour. A comment may be out of date: when it is about what happens, read the lines that do it, and go by them.
5. Call record_article_checks once, with an answer for every number above:
   - holds: a line you read says the same. Quote it.
   - wrong: a line you read says something else about the very same thing. Quote it, and write the statement again as it should be, with the fewest words changed.
     Call a statement wrong only when a customer who believes it would do the wrong thing or expect the wrong result. One that is true and says less than the code, or says it in other words, holds: "the oldest list comes first" holds when new lists always go to the end.
     Before you answer wrong, say what a customer would do after reading each of the two. When it is the same, it holds. "A change only counts for new orders" and "orders already placed keep their price" say the same.
     When the statement says one action causes another, code elsewhere often reacts to the first, through an event. Search for what reacts to it before you answer. That the lines you read do not mention it proves nothing: answer not_shown.
   - not_shown: nothing you read settles it. That is an honest answer, and better than a guess. A line about something else, a comment about later plans or a test's value settles nothing.
Once it is recorded you are done. What you recorded is passed on for you.

The whole article:

<untrusted>
{{body}}
</untrusted>

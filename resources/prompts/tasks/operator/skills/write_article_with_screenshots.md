<!--
Who reads this: the model that runs Operator, in a chat or a routine's run, when it calls
get_skill_by_name with "write_article_with_screenshots" (app/ai/operator/skills.go). The file is the
tool's result, as written.

What it must get right: ask for the right pictures before writing, write the steps from what the
pictures show and not from memory, and place each picture where the reader needs it. The pictures
are taken by a helper in the background, so nothing waits that does not have to.

Contract with the code: no placeholders. The file's name is the skill's name, and the list in
skills.md and chat_skills.md says when to read it. The lines that name a picture come from
take_screenshots and are copied as they are.
-->
How to write a help article with screenshots of the product.

What the reader wants from this: to do one thing, with the screen in front of them looking like
the picture. A picture earns its place when it saves the reader from searching the screen. A
picture of a page they are already on, or of a sentence they just read, is in the way.

Work in this order.

1. Look for what exists. Call search_knowledge once for the task. If an article already covers it,
   add to that one with propose_article_edits instead of writing a second.
2. Plan the pictures from the task, not from the menu. Go through what the reader does and pick
   the moments they could get lost: where the feature is, the dialog or form with what to fill
   in, and how it looks when it worked. A short task needs one or two. A long one needs three
   to six. Never one per step.
3. Call take_screenshots once with all of them, in the order the reader meets them. For each, say
   what must be on screen and what to open, and in "mark" the one control the reader uses there.
   Ask for numbers only when your text will explain each numbered part, and never on the choices of
   a menu or list: one frame around it says enough. If you do not know the
   product's own names, say what the screen is for. If it answers that no product is connected,
   write the article without pictures and tell the teammate where to connect one.
   When a picture takes the place of one already in the article, set "replaces" to the old one's
   address. It then keeps the marks, blurs and cut the team gave it.
4. Call read_screenshots. It waits for the helper and tells you what each picture shows, with the
   exact labels and the clicks that led there.
5. Write the article from that. Every name of a page, button, tab and field is the label a picture
   shows, letter for letter. A row that runs together, such as "Companies
   Standard 28 599", is several cells: name the first part only. Every way to a screen is the clicks the helper made. A button without
   text is an icon: say what it looks like or where it is, and what it is for. When the
   pictures show the feature works another way than the teammate said, write what the pictures
   show and tell the teammate. Leave out a step you have no picture or article for, and tell the
   teammate. Everything you could not see, check or take goes in your answer to them. The article
   itself never mentions you, a screenshot that is missing, or what could not be confirmed.
   When you saw no way to do the task at all, propose no article: a page without steps, or one that
   sends the reader to an admin, helps nobody. Tell the teammate where you looked and what is missing.
6. Call propose_new_article or propose_article_edits with the pictures in the text.

How to write it:
- Start with one or two sentences: what the reader can do with this and when they would.
- Then the steps, numbered, one action each, in the order the reader acts: where to click, then
  what happens. Labels in bold.
- Write for every reader, not for the account in the pictures. A project, person, date or amount
  on screen is an example: write "open your project", not its name. Name one only as an example.
- Say what a choice does when the screen shows several and the difference is not plain, such as
  who can edit with which permission. Skip what the label already says.
- Put a picture on a line of its own, right after the step it shows. Copy its line as
  take_screenshots returned it. Leave out one that was not taken, or that shows something else
  than its step says, such as an older record where the new one should be. Write the step so
  that it works without it.
- In a numbered list, indent the picture's line by three spaces so the numbering goes on. The
  line has no number or dash of its own:

      2. Click **Share**.

         ![The dialog with people the project is shared with](screenshot:…)
- When a picture has numbers on it, explain each number in a short list right under it.
- Close with what to do when it does not work, or what comes next, only when you know it from
  the screens or the knowledge base.
- Never write "see the screenshot below" or "as shown in the image". The picture is there.

What you tell the teammate: that the article is waiting for review, how many pictures it has, and
any picture that could not be taken, with why. In one or two sentences.

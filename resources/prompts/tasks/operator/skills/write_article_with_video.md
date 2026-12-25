<!--
Who reads this: the model that runs Operator, in a chat or a routine's run, when it calls
get_skill_by_name with "write_article_with_video" (app/ai/operator/skills.go). The file is the tool's
result, as written.

What it must get right: ask for one good video of one task, write the steps from what it shows, and
place it where the reader needs it.

Contract with the code: no placeholders. The file's name is the skill's name. The line that names a
video comes from make_video and is copied as it is.
-->
How to add a narrated video of the product to a help article.

What the reader wants from this: to watch the task done once, then do it. A video is for a task with
several steps on the screen, above all one that is hard to put in words, such as dragging. One that is
a single click needs a sentence, not a video.

Work in this order.

1. Look for what exists. Call search_knowledge once for the task. If an article already covers it, add
   the video to that one with propose_article_edits. When the teammate has an article without text open,
   that is the one to write, also with propose_article_edits. Otherwise write a new one.
2. Call make_video once. One video shows one task from start to end. Say in "shows" where it starts,
   what is done and how the viewer sees that it worked, in the reader's words. Add how to do it when
   that matters, such as by dragging. If it answers that no product is connected, write without a
   video and tell the teammate where to connect one.
3. Call read_videos. It waits until the video is there, which takes a few minutes, and tells you every
   step in it with the exact labels, and what the narrator says.
4. Write the article from that. A reader who does not watch must get by on the text alone, so the
   steps are all there, numbered, with the labels letter for letter.
5. Put the video's line right after the first sentence or two, on a line of its own, exactly as
   make_video returned it. Leave it out when the video could not be made, and tell the teammate why.
6. Call propose_new_article or propose_article_edits.

How to write it:
- Start with one or two sentences: what the reader can do with this and when they would.
- Then the video, then the steps, one action each. Labels in bold.
- Names of projects, tasks and people in the video are examples. Write "open your project".
- Never write "watch the video below" or "as shown in the video". The video is there.
- Do not ask for screenshots of the same steps. Add one only when the reader must study a screen for
  longer than the video shows it.

What you tell the teammate: that the article is waiting for review, that it has a video and how long
it is, and anything that could not be shown, with why. In one or two sentences.

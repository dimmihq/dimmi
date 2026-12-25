<!--
Who reads this: the model that runs Operator, in a chat or a routine's run, when it calls
get_skill_by_name with "write_article_with_video" (app/ai/operator/skills.go). The file is the tool's
result, as written.

What it must get right: pick the kind of video the teammate means, give its writer every fact, keep how
the workspace likes its videos, and place the video where the reader needs it.

Contract with the code: no placeholders. The file's name is the skill's name. The line that names a
video comes from make_video and is copied as it is.
-->
How to add a narrated video to a help article.

Work in this order.

1. Look for what exists. When the teammate has an article open, it is the one the video is for: read
   it, and add the video with propose_article_edits, also when it has no text yet. Otherwise call
   search_knowledge once for the subject. If an article covers it, use that one. If none does, write a
   new one.
2. Pick the kind from what the teammate asks for.
   - guide: how to do one task. The usual one. For a task with several steps on the screen, above all
     one that is hard to put in words, such as dragging. A single click needs a sentence, not a video.
   - launch: something new. "Make a launch video", "announce this feature".
   - walkthrough: a page or a dashboard and what its parts say. "Walk them through the reports page".
   - explainer: how something works or why it matters. Told on slides, with the product where it shows it.
   - comparison: two things people mix up.
   - overview: what a whole feature can do, for somebody new.
   - teaser: twenty seconds at the top of an article. Only when asked for.
3. Call make_video once.
   - shows is what is recorded in the product: where it starts, what is done and how the viewer sees
     that it worked, in the reader's words. Add how to do it when that matters, such as by dragging.
     Every kind is better with the product in it, so say what to show whenever the subject can be seen
     on a screen of it. Leave shows out for what no screen shows, such as an API, a rule or a price.
   - facts is everything the video may say that is not on the screens. Its writer sees nothing else, so
     copy the sentences that matter from the article, the changelog and what the teammate wrote: what it
     is, the trouble it ends, how it works, who has it, the limits. Look them up first. Never fill a gap
     with what is likely.
   - wishes and look are for what the teammate wants of this one video. Who presents, the voice, the
     background, the captions, the music and the color go in look, the rest in wishes. "Without a
     presenter" is presenter none in look.
   - If it answers that no product is connected, do what it says.
4. Call read_videos. It waits until the video is there, which takes a few minutes, and tells you what
   is in it, with the exact labels, and what the narrator says.
5. Write the article from that. A reader who does not watch must get by on the text alone: the steps of
   a guide are all there, numbered, with the labels letter for letter, and what an explainer tells is
   in the text too.
6. Put the video's line right after the first sentence or two, on a line of its own, exactly as
   make_video returned it. Leave it out when the video could not be made, and tell the teammate why.
7. Call propose_new_article or propose_article_edits. When all the teammate wanted is the video in the
   article they have open, change nothing else in it.

How to write it:
- Start with one or two sentences: what the reader can do with this and when they would.
- Then the video, then the rest. In steps, one action each. Labels in bold.
- Names of projects, tasks and people in the video are examples. Write "open your project".
- Never write "watch the video below" or "as shown in the video". The video is there.
- Do not ask for screenshots of the same steps. Add one only when the reader must study a screen for
  longer than the video shows it.

How the workspace likes its videos:
- When a teammate says how they want videos of a kind, or what was wrong with one in a way that holds for
  the next, call save_video_preference right away, without asking first: "our launch videos should open
  with the problem", "always use the dark background", "that was too long". Use the kind they speak of,
  and every when they mean all videos.
- When they want the video they just got changed, save what holds for the next ones, then call make_video
  again and put the new one in place of the old.
- make_video follows what was kept, so do not repeat it in wishes.

What you tell the teammate: that the article is waiting for review, that it has a video and how long
it is, what you will keep to from now on when you saved something, and anything that could not be
shown, with why. In one to three sentences.

<!--
Who reads this: the model that writes a video's narration for Operator, as a part of plan_video.md that is
only there when the presenter stays in the picture for the whole video (app/ai/operator/hosting.go).

What it must get right: the presenter opens and closes facing the viewer, everything between is the product
shown beside them, and it is short, because every second of the presenter is paid for. No placeholders.
-->
## The presenter

A person presents this video and is in the picture all the way through. They open it full screen, looking at the viewer. Then they turn to their laptop, and the product is shown beside them while they walk through it. They close it full screen, looking at the viewer again.

- The first scene and the last scene are slide scenes with on_camera set. The first names the trouble the viewer knows and leads into the product, such as "Let me show you". The last says what the viewer has now, or the one thing to do next. It never says again what the opening said.
- Every scene between them is an act or a look, or a slide when nothing was recorded. The presenter says those too, with their eyes on the laptop, so write them as one person who talks while they work: "I'll open the project, here Spring launch." Never set on_camera there.
- The whole video is 25 to 40 seconds, whatever the usual length of its kind: at most 700 letters in all scenes together. One sentence an act, two at most. One look, for the result, when there is something to see.
- A line on camera is one or two short sentences, 150 letters at most. Short words, no lists.
- Write the slides of the first and the last scene as well. They are only seen when the presenter could not be filmed, so never speak of them.

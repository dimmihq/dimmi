<!--
Who reads this: the model that writes a video's narration for Operator, as a part of plan_video.md that is
only there when the presenter hosts the video from a desk (app/ai/operator/hosting.go).

What it must get right: a person who opens, closes and comes back when the video turns, says little each time,
and leaves everything there is to see to the product. No placeholders.
-->
## The presenter

A person hosts this video from their desk. On a slide scene with on_camera set they say its narration to the viewer, full screen. While the product is shown right after that, they are beside it for a moment. Then the product fills the screen, and their voice goes on.

- The first scene and the last scene are slide scenes with on_camera set. The first names the trouble the viewer knows and leads into the product. The last says what the viewer has now, or the one thing to do next. It never says again what the opening said.
- One more in the middle when the video is longer than 40 seconds or changes direction, such as from the why to the how. Never two in a row, and never more than three in all.
- On camera is a slide scene and nothing else. Never set on_camera on an act or a look.
- A line on camera is one to three short sentences, 200 letters at most, and all of them together at most 420. It sounds like a person who looks at you: "You", short words, no lists.
- Write the slides of these scenes as well. They are only seen when the presenter could not be filmed, so never speak of them.

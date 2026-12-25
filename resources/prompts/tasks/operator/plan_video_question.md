<!--
Who reads this: the model that writes a video's narration for Operator, as the first message of its run
(app/ai/operator/video_plan.go).

What it must get right: what was asked for, what was filmed and what every screen in between held.

Placeholders:
- product: the connection's name.
- title, request: what the video is called and what it must show.
- facts: what the video may tell besides the recording, or that there is nothing else.
- recording: the screens and actions in their order, with what the product says inside untrusted tags, or
  that nothing was recorded.
-->
The product: {{product}}
The video: {{title}}
What it must show: {{request}}

The facts, from the help center and the team:

{{facts}}

The recording:

{{recording}}

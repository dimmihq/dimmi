<!--
Who reads this: the model that writes a video's narration for Operator, as the first message of its run
(app/ai/operator/video_plan.go).

What it must get right: what was asked for, what was filmed and what every screen in between held.

Placeholders:
- product: the connection's name.
- title, request: what the video is called and what it must show.
- outcome: what the rehearsal said at the end, which can be wrong.
- recording: the screens and actions in their order, with what the product says inside untrusted tags.
-->
The product: {{product}}
The video: {{title}}
What it must show: {{request}}
How the rehearsal said it ended, where the last screen is right if they differ: {{outcome}}

The recording:

{{recording}}

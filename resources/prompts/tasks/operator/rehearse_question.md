<!--
Who reads this: the model that rehearses a video for Operator, as the first message of its run
(app/ai/operator/rehearse.go).

What it must get right: what the video must show, how to sign in, and where the browser is now.

Placeholders:
- product, address: the connection's name and address, written by an admin.
- sign_in: how to sign in, or that there is no account.
- instructions: what an admin wrote about finding the way in the product, trusted.
- guidance: what the agent that writes the article added.
- title, request: what the video is called and what it must show.
- tour: rehearse_tour.md for a video that shows a page as a whole, or nothing.
- before: what an earlier try ended with, or nothing.
- page: the page the browser is on, with what the product says inside untrusted tags.
-->
The product: {{product}}, at {{address}}.

Signing in: {{sign_in}}

Notes from the team about this product: {{instructions}}

Notes from the writer: {{guidance}}

The video: {{title}}
What it must show: {{request}}
{{tour}}
{{before}}
The browser is here now:

{{page}}

<!--
Who reads this: the model that takes screenshots for Operator, as the first message of its run
(app/ai/operator/browse.go).

What it must get right: which pictures are wanted, how to sign in, and where the browser is now.

Placeholders:
- product, address: the connection's name and address, written by an admin.
- sign_in: how to sign in, or that there is no account.
- instructions: what an admin wrote about finding the way in the product, trusted.
- guidance: what the agent that writes the article added.
- screenshots: the pictures to take, numbered.
- page: the page the browser is on, with what the product says inside untrusted tags.
-->
The product: {{product}}, at {{address}}.

Signing in: {{sign_in}}

Notes from the team about this product: {{instructions}}

Notes from the writer: {{guidance}}

The screenshots to take:
{{screenshots}}

The browser is here now:

{{page}}

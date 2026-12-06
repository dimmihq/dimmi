<!--
Who reads this: the decision model, or the workspace's chat model when no decision model is set up,
as the question of one choice (app/ai/roommessages/roommessages.go, through app/ai/aidecision). It
runs on every top-level message a customer posts in a chat room the company shares with its
customers, such as a Slack channel. The paths are "new" and one "continues_N" per open
conversation, described by room_message_new.md and room_message_continues.md; "none" means the
message needs nothing. The new message and the open conversations, newest first and numbered from
1, arrive inside <untrusted>, each cut short.

What it must get right: a missed request leaves a customer unanswered, chatter read as a request
opens a conversation nobody asked for, and a message joined to the wrong conversation mixes two
customers' problems, which is worse than a second conversation about the same thing.

aidecision caps this text at 1000 characters.
-->
A customer just posted the new message in a chat channel the company shares with its customers. Pick the open conversation it continues; else "new" when it needs the company; else none, when it needs nothing (greetings, thanks, jokes, people talking among themselves). Continue one only when a single answer serves both: more detail, a chase, a correction, or the same problem in the same part of the product. Sharing a subject is not enough. A follow-up that only makes sense with what its author said before ("forgot to say…", "still happening") continues that author's conversation. Something new is "new", even from an open conversation's author.

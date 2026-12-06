<!--
Added after room_message.md for chat rooms whose request sensitivity is "aggressive"
(app/ai/verdicts/room_messages.go). These teams would rather answer a message that needed nothing
than miss one that did.

It must only move the doubtful cases. Plain chatter must stay chatter, or the room fills with
conversations nobody asked for.
-->
## This channel would rather catch every request

The team in this channel prefers answering a message that needed nothing over missing one that did. When unsure whether a message is `chatter` or something the team should see, choose `new`, or `continues` when it fits an open conversation. Messages that are plainly chatter, such as greetings, thanks, reactions and people talking among themselves, stay `chatter`.

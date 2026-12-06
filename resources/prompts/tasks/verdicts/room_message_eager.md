<!--
Added after room_message.md, or room_message_question.md for the decision model, for chat rooms
whose request sensitivity is "aggressive" (app/ai/verdicts/room_messages.go). These teams would rather answer a message that needed nothing
than miss one that did.

It must only move the doubtful cases. Plain chatter must stay chatter, or the room fills with
conversations nobody asked for.
-->
## This channel would rather catch every request

The team in this channel prefers answering a message that needed nothing over missing one that did. When unsure whether a message is `chatter` or something the team should see, choose `new`, or the open conversation it continues when one fits. Messages that are plainly chatter, such as greetings, thanks, reactions and people talking among themselves, stay `chatter`.

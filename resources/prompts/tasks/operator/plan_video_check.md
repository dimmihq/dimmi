<!--
Who reads this: the model that writes a video's narration for Operator, as the tool result of its first
script that fits the recording (app/ai/operator/video_plan.go).

What it must get right: read the script the way a viewer hears it, against what goes wrong most, and
send it once more. The second script is the one that is spoken. No placeholders.
-->
The script can be made. Before it is spoken, read it aloud in your head once as a viewer who has never seen this product, and check:

1. Examples. Does every name of a project, task, person or thing from the screens come with a word that makes it an example the first time ("here", "for example", "in this one")? Could any of them be heard as an instruction?
2. Labels. Is every control called what is written on the screen? A thing listed as having no text must be described by its icon and place, never called by the description in the list.
3. Order. Does each act say what to do before it happens, and never as if it were done already?
4. Pointing. Is each highlight on the very thing the words name at that moment, and as small as that thing?
5. The form. Is it as long as this kind of video should be, and does it open and end the way that kind does? Does it do everything the team wants?
6. Slides. Could the viewer read each in two seconds? Does any repeat the narration word for word, or the slide before?
7. Facts. Is every claim on a screen or in the facts? Cut the ones that are not.
8. Sound. Would you say every sentence like this to a colleague? Cut what adds nothing, and any sentence that repeats the one before.

Then call write_video_script again with the improved script, or with the same one when nothing needs to change.

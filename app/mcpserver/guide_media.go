/*
|--------------------------------------------------------------------------
| The Guide On Screenshots, Videos And Presenters
|--------------------------------------------------------------------------
|
| Operator is the one that opens a customer's product and takes pictures
| of it, so an assistant asks Operator for them. Videos are made only for
| who asks in dimmi itself, because Claude's store allows no
| connector that makes them; an assistant explains them and sends the
| person there. This chapter says what has to be set up first and what to
| tell the person. It names the API's own tools; a selection puts its
| own in their place.
|
*/

package mcpserver

/*
MediaGuide is what an agent reads before a help article gets pictures or
a video.
*/
func MediaGuide() string {
	return mediaSteps + "\n\n" + mediaFacts
}

/*
mediaSteps is when to have pictures taken, and how, and where videos
are made.
*/
const mediaSteps = `Screenshots, narrated videos and presenters for help articles:
You cannot open the customer's product yourself. Operator can: it signs in with a test account, takes and marks
the pictures and writes the article's steps from what it saw. You ask it with dimmi_ask_operator, and the article
comes back as a suggestion to review. Videos and presenters cannot be made from here. Operator makes them for
people who ask in dimmi itself, so explain them and send the person there.

When to use it:
	- An article that tells readers how to do something in the product: have Operator write it with screenshots
   when a product is connected, without being asked for pictures, unless they want text only. First tell the
   person in a sentence that Operator takes them, that it needs a few minutes and that it spends the
   workspace's AI budget.
	- A policy, a price, a rule or a small text fix: write it yourself. It needs no pictures.
	- A video or a presenter: do not ask Operator for one, it refuses. Write the article, then tell the person to
   open it in dimmi, open Operator there and ask. Give them the sentence to paste. A routine you set up makes
   none either.

Check what is set up:
	- dimmi_list_product_connections shows the connected products. signed_in_at says when Operator last got in and
   last_error why it could not. browser_available false means this server cannot visit a product.
	- With no product connected, write the article without pictures and tell the person how to connect one: an
   admin opens Settings, Screenshots, Connect a product in dimmi, and fills in its address and a test account
   with sample data. Test sign-in says at once whether it works. Never ask for the password in the chat.
	- Operator only looks around the product unless Allow changes in this account is on. Steps that show only
   after saving, such as a new project in a list, need it. It never deletes, pays, sends or invites.
	- dimmi_get_video_settings shows the voice, the look and who presents, with everything to choose from.
   videos_available false means this server makes no videos, presenters_available false that nobody can be put
   on camera. presenters_enabled false means they are off: an admin turns them on under Settings, Videos. An
   empty presenter means videos have a voice and nobody on camera.

Ask Operator:
	- Say what the article is for and who reads it, what to show, and the names of the pages or buttons you know.
   Name the product when there are several. Ask for the article with screenshots.
	- For an article that exists, send viewing with page article and its id, and say what to change or add.
	- When the answer says Operator is still working, tell the person, and read the thread again in a minute or
   two. Do not ask a second time: that starts and pays for the work twice.
	- Then show the person the suggestion, apply it once they agree, and publish when they ask. Tell them about
   every picture Operator could not take, and why.`

/*
mediaFacts is what to tell a person about each kind.
*/
const mediaFacts = `What screenshots are:
	- Up to 8 pictures of the real product at a time, with an arrow, a frame or numbers drawn on them. In the
   article's editor the person can take one again, mark it, blur it or crop it.

Send the person to dimmi for a video:
	- They open the article in dimmi, open Operator and ask. A good ask names the kind, what to show in the product
   and every fact that is not on the screens, such as limits and prices. Write it for them, such as: "Make a launch
   video for our Kanban view and add it to this article. It is free for everybody. Show how a card is dragged to
   another column."
	- They can add how this one should be: "with Daniel, in the office", "without a presenter", "under a minute".

What videos are:
	- A real recording of the product, slides, or both, with a voice and captions. One takes a few minutes, and
   one request makes 3 at most. Explainers and launch videos can be made of slides with no product connected.
	- Kinds: guide for one task, launch for something new, walkthrough for a page and its parts, explainer for how
   something works, comparison for two things people mix up, overview for a whole feature, teaser for twenty
   seconds at the top of an article.
	- The person chooses the voice, language, captions, music and color under Settings, Videos. What they tell
   Operator about "all our videos" or "our launch videos" is kept for the next ones. "Just this time" is not.

What presenters are:
	- A person made by AI who hosts the video on camera. Some come with dimmi; under Settings, Videos
   the person picks one or describes their own. Tell the person that the presenter is not real, and that some
   places, such as the EU, have rules about telling viewers.
	- They stand in a studio, an office or a home. The usual look is With a side panel: full screen, with the key
   points in a panel in the brand's color, and the product full screen in between. The others are At a desk,
   Beside the product, In front of the product, In the corner, and Start and end only.
	- On dimmi Cloud they are off until an admin switches on Put a presenter on camera under Settings, Videos and
   adds the workspace's own OpenRouter or Meta key. Never ask for the key in the chat.
	- That provider bills about 8 cents for each second on camera, so 30 seconds from start to end is about $2.40.
   With a side panel, At a desk and Start and end only cost less. dimmi adds the flat price
   presenter_video_fee_usd shows for each video with a presenter, and again for each new recording.`

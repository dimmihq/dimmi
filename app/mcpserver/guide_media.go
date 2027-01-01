/*
|--------------------------------------------------------------------------
| The Guide On Screenshots, Videos And Presenters
|--------------------------------------------------------------------------
|
| Operator is the one that opens a customer's product, takes pictures of
| it and has videos made, so an assistant asks Operator for them. This
| chapter says what it can ask for, what has to be set up first and what
| to tell the person. It names the API's own tools; a selection puts its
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
mediaSteps is when to have pictures or a video made, and how.
*/
const mediaSteps = `Screenshots, narrated videos and presenters for help articles:
You cannot open the customer's product yourself. Operator can: it signs in with a test account, takes and marks
the pictures, records the videos and writes the article's steps from what it saw. You ask it with
dimmi_ask_operator, and the article comes back as a suggestion to review.

When to use it:
	- An article that tells readers how to do something in the product: have Operator write it with screenshots
   when a product is connected, without being asked for pictures, unless they want text only. First tell the
   person in a sentence that Operator takes them, that it needs a few minutes and that it spends the
   workspace's AI budget.
	- A policy, a price, a rule or a small text fix: write it yourself. It needs no pictures.
	- A video: only when the person asks for one or says yes to your offer.
	- A person on camera: say what it costs first, unless they asked for one by name.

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
   on camera. An empty presenter means videos have a voice and nobody on camera.

Ask Operator:
	- Say what the article is for and who reads it, what to show, and the names of the pages or buttons you know.
   Name the product when there are several. Ask for the article with screenshots, or with a video.
	- For an article that exists, send viewing with page article and its id, and say what to change or add.
	- For a video give it every fact it may say that is not on the screens, such as limits, plans and prices.
   Never fill a gap with a guess.
	- Say how this one should be, in plain words: "with Daniel, in the office", "without a presenter", "about 30
   seconds".
	- When the answer says Operator is still working, tell the person, and read the thread again in a minute or
   two. Do not ask a second time: that starts and pays for the work twice.
	- Then show the person the suggestion, apply it once they agree, and publish when they ask. Tell them about
   every picture or video Operator could not make, and why.`

/*
mediaFacts is what to tell a person about each kind.
*/
const mediaFacts = `What screenshots are:
	- Up to 8 pictures of the real product at a time, with an arrow, a frame or numbers drawn on them. In the
   article's editor the person can take one again, mark it, blur it or crop it.

What videos are:
	- A real recording of the product, slides, or both, with a voice and captions. One takes a few minutes, and
   one request makes 3 at most. Explainers and launch videos can be made of slides with no product connected.
	- Kinds: guide for one task, launch for something new, walkthrough for a page and its parts, explainer for how
   something works, comparison for two things people mix up, overview for a whole feature, teaser for twenty
   seconds at the top of an article.
	- The person chooses the voice, language, captions, music and color under Settings, Videos. What they tell
   Operator about "all our videos" or "our launch videos" is kept for the next ones. "Just this time" is not.

What presenters are:
	- A person made by AI who hosts the video on camera. Some come with dimmi; under Settings, Videos, Presenter
   the person picks one or describes their own. Tell the person that the presenter is not real, and that some
   places, such as the EU, have rules about telling viewers.
	- They stand in a studio, an office or a home. The usual look is With a side panel: full screen, with the key
   points in a panel in the brand's color, and the product full screen in between. The others are At a desk,
   Beside the product, In front of the product, In the corner, and Start and end only.
	- A second on camera costs about 8 cents, so 30 seconds from start to end is about $2.40. With a side panel,
   At a desk and Start and end only cost less. It counts toward the workspace's monthly AI cap.`

/*
|--------------------------------------------------------------------------
| The Guide On Screenshots
|--------------------------------------------------------------------------
|
| Operator is the one that opens a customer's product and takes pictures
| of it, so an assistant asks Operator for them. This chapter says what
| has to be set up first and what to tell the person. It names the API's
| own tools; a selection puts its own in their place.
|
| Claude's store lists no connector that makes videos with AI, or that
| helps to write the request for one. So an assistant gets a link to
| dimmi for those and nothing else: no kinds, no voices, no example.
|
*/

package mcpserver

/*
MediaGuide is what an agent reads before a help article gets pictures.
*/
func MediaGuide() string {
	return mediaSteps + "\n\n" + mediaFacts
}

/*
mediaSteps is when to have pictures taken, and how.
*/
const mediaSteps = `Screenshots for help articles:
You cannot open the customer's product yourself. Operator can: it signs in with a test account, takes and marks
the pictures and writes the article's steps from what it saw. You ask it with dimmi_ask_operator, and the article
comes back as a suggestion to review. This connection covers screenshots only. People make videos in dimmi itself:
when someone wants one, give them https://trydimmi.com/docs/help-center/videos/ and nothing more.

When to use it:
	- An article that tells readers how to do something in the product: have Operator write it with screenshots
   when a product is connected, without being asked for pictures, unless they want text only. First tell the
   person in a sentence that Operator takes them, that it needs a few minutes and that it spends the
   workspace's AI budget.
	- A policy, a price, a rule or a small text fix: write it yourself. It needs no pictures.

Check what is set up:
	- dimmi_list_product_connections shows the connected products. signed_in_at says when Operator last got in and
   last_error why it could not. browser_available false means this server cannot visit a product.
	- With no product connected, write the article without pictures and tell the person how to connect one: an
   admin opens Settings, Screenshots, Connect a product in dimmi, and fills in its address and a test account
   with sample data. Test sign-in says at once whether it works. Never ask for the password in the chat.
	- Operator only looks around the product unless Allow changes in this account is on. Steps that show only
   after saving, such as a new project in a list, need it. It never deletes, pays, sends or invites.

Ask Operator:
	- Say what the article is for and who reads it, what to show, and the names of the pages or buttons you know.
   Name the product when there are several. Ask for the article with screenshots.
	- For an article that exists, send viewing with page article and its id, and say what to change or add.
	- When the answer says Operator is still working, tell the person, and read the thread again in a minute or
   two. Do not ask a second time: that starts and pays for the work twice.
	- Then show the person the suggestion, apply it once they agree, and publish when they ask. Tell them about
   every picture Operator could not take, and why.`

/*
mediaFacts is what to tell a person about the pictures.
*/
const mediaFacts = `What screenshots are:
	- Up to 8 pictures of the real product at a time, with an arrow, a frame or numbers drawn on them. In the
   article's editor the person can take one again, mark it, blur it or crop it.`

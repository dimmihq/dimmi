/*
|--------------------------------------------------------------------------
| The Everyday Tools That Write
|--------------------------------------------------------------------------
|
| The blends that create or change something: with the id of a record
| they change it, without one they start a new one. What readers and
| customers see changes only through publishing and unpublishing, which
| the person approves each time.
|
*/

package mcpserver

/*
saveArticle is the tool dimmi_save_article.
*/
func saveArticle() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_article", Title: "Save an article draft",
			Use: "Writes a help article. With article it saves that article's working copy, only the fields " +
				"sent; without it, it starts a new draft in help_center. Readers see nothing until " +
				"dimmi_publish_content. With article and locale it saves the translation into that language " +
				"instead. Check dimmi_search_knowledge first so nothing is written twice. For a how-to about " +
				"the product, have dimmi_ask_operator write it with screenshots when a product is connected " +
				"(dimmi_list_workspace_items with kind=products).",
			Returns: "the article with its id and lock_version.",
			Next: []string{
				"dimmi_publish_content: put it live once the person has read it",
			},
			Params: map[string]string{
				"article":     "Id of the article to change (art_...). Leave out to write a new one.",
				"help_center": "Id of the help center (hc_...) for a new article. Leave out when changing one.",
				"locale": "To translate the article: the language, as a code such as fr or pt-BR. Leave out for " +
					"the article itself.",
				"slug": "The part of the address that names it, such as refund-policy. Made from the " +
					"title when left out.",
			},
		},
		Picks: []Pick{
			{Tool: "update_article_translation", With: "article", And: "locale"},
			{Tool: "update_article", With: "article", Keep: []string{
				"title", "body_markdown", "description", "collection_id", "slug", "seo", "visibility", "lock_version",
			}},
			{Tool: "create_help_center_article"},
		},
	}
}

/*
saveCollection is the tool dimmi_save_collection.
*/
func saveCollection() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_collection", Title: "Save a help center collection",
			Use: "Adds a collection to file articles under, or renames and moves one. With collection it " +
				"changes that one; without it, it adds one to help_center. With collection and locale it " +
				"translates it. There is no draft: readers see it at once.",
			Returns: "the collection.",
			Params: map[string]string{
				"collection": "Id of the collection to change (col_...). Leave out to add a new one.",
				"locale":     "To translate the collection: the language, as a code such as fr or pt-BR.",
				"help_center": "Id of the help center (hc_...) for a new collection. Leave out when changing " +
					"one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_collection_translation", With: "collection", And: "locale"},
			{Tool: "update_collection", With: "collection"},
			{Tool: "create_help_center_collection"},
		},
	}
}

/*
saveChangelogEntry is the tool dimmi_save_changelog_entry.
*/
func saveChangelogEntry() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_changelog_entry", Title: "Save a changelog draft",
			Use: "Writes a changelog entry. With entry it saves that entry's working copy, only the fields " +
				"sent; without it, it starts a new draft in help_center. Readers and subscribers see nothing " +
				"until dimmi_publish_content.",
			Returns: "the entry with its id and lock_version.",
			Next: []string{
				"dimmi_publish_content: put it live once the person has read it",
			},
			Params: map[string]string{
				"entry":       "Id of the changelog entry to change (cle_...). Leave out to write a new one.",
				"help_center": "Id of the help center (hc_...) for a new entry. Leave out when changing one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_changelog_entry", With: "entry"},
			{Tool: "create_help_center_changelog_entry"},
		},
	}
}

/*
saveProcedure is the tool dimmi_save_procedure.
*/
func saveProcedure() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_procedure", Title: "Save a procedure draft",
			Use: "Writes a procedure, the step-by-step playbook the AI agent follows for one kind of " +
				"request. Without procedure it starts an empty draft with a name; with it, it saves that " +
				"one's name or steps. Customers see no change until dimmi_publish_content. Read one with " +
				"dimmi_get_record to see how steps are written.",
			Returns: "the procedure with its id and lock_version.",
			Next: []string{
				"dimmi_simulate_procedure: try it as a customer would",
				"dimmi_publish_content: put it live once the person agrees",
			},
			Params: map[string]string{
				"procedure": "Id of the procedure to change (prc_...). Leave out to start a new one, which " +
					"takes only a name.",
			},
		},
		Picks: []Pick{
			{Tool: "update_procedure", With: "procedure"},
			{Tool: "create_procedure"},
		},
	}
}

/*
publishContent is the tool dimmi_publish_content.
*/
func publishContent() Blend {
	return Blend{
		Doc: Doc{
			Name: "publish_content", Title: "Publish",
			Use: "Puts the saved working copy of one thing live: an article, its translation or a changelog " +
				"entry for readers, a procedure, an AI agent, a workflow or a series. Send exactly one of " +
				"article, entry, procedure, agent, workflow or series, and locale with article for a " +
				"translation. Show the person what will go live first. A broadcast goes out with " +
				"dimmi_send_broadcast instead.",
			Returns: "what was published.",
			Params: map[string]string{
				"article":   "Id of the article to publish (art_...).",
				"entry":     "Id of the changelog entry to publish (cle_...).",
				"procedure": "Id of the procedure to publish (prc_...).",
				"agent":     "Id of the AI agent to publish (aia_...).",
				"workflow":  "Id of the workflow to publish (wf_...).",
				"series":    "Id of the series to publish (srs_...).",
				"locale":    "With article: publish its translation into this language instead.",
				"note":      "What changed, for the history. For a workflow or a series.",
			},
		},
		Picks: []Pick{
			{Tool: "publish_article_translation", With: "article", And: "locale"},
			{Tool: "publish_article", With: "article"},
			{Tool: "publish_changelog_entry", With: "entry"},
			{Tool: "publish_procedure", With: "procedure"},
			{Tool: "publish_ai_agent", With: "agent"},
			{Tool: "publish_workflow", With: "workflow"},
			{Tool: "publish_series", With: "series"},
		},
	}
}

/*
unpublishContent is the tool dimmi_unpublish_content.
*/
func unpublishContent() Blend {
	return Blend{
		Doc: Doc{
			Name: "unpublish_content", Title: "Unpublish",
			Use: "Takes one thing down or stops it, and keeps it: an article, its translation or a changelog " +
				"entry from readers, a procedure from the AI agent, an AI agent, a live workflow or series, or " +
				"a scheduled broadcast before it goes out. Nothing is deleted. Send exactly one of article, " +
				"entry, procedure, agent, workflow, series or broadcast. dimmi_publish_content puts it back, " +
				"with its latest working copy.",
			Returns: "what was unpublished or stopped.",
			Params: map[string]string{
				"article":   "Id of the article to take down (art_...).",
				"entry":     "Id of the changelog entry to take down (cle_...), or whose schedule to cancel.",
				"procedure": "Id of the procedure to take from the AI agent (prc_...).",
				"agent":     "Id of the AI agent to switch off (aia_...).",
				"workflow":  "Id of the workflow to pause (wf_...).",
				"series":    "Id of the series to pause (srs_...); everyone on it stays where they stand.",
				"broadcast": "Id of the scheduled broadcast to turn back into a draft (bcst_...).",
				"locale":    "With article: take down its translation into this language instead.",
			},
		},
		Picks: []Pick{
			{Tool: "unpublish_article_translation", With: "article", And: "locale"},
			{
				Tool: "update_article", With: "article", Keep: []string{"article"},
				Fixed: map[string]any{"status": "draft"},
			},
			{Tool: "unpublish_changelog_entry", With: "entry"},
			{Tool: "unpublish_procedure", With: "procedure"},
			{Tool: "unpublish_ai_agent", With: "agent"},
			{
				Tool: "update_workflow", With: "workflow", Keep: []string{"workflow"},
				Fixed: map[string]any{"status": "paused"},
			},
			{Tool: "pause_series", With: "series"},
			{Tool: "cancel_broadcast", With: "broadcast"},
		},
	}
}

/*
saveTicket is the tool dimmi_save_ticket.
*/
func saveTicket() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_ticket", Title: "Save a ticket",
			Use: "Creates a ticket, or changes one. With ticket it changes that one: state, fields, " +
				"assignee, priority; with ticket and body it writes an internal note on it instead, and with " +
				"ticket and kind it links it to another ticket or a conversation. Without ticket it creates " +
				"one from type_id and title; send conversation_id to open it for a conversation. Find types " +
				"and states with dimmi_list_workspace_items.",
			Returns: "the ticket with its reference, such as T-482, or the note or link.",
			Params: map[string]string{
				"ticket":  "Id or reference of the ticket to change (tkt_... or T-482). Leave out to create one.",
				"type_id": "Id of the ticket type (tktt_...). A new ticket needs one.",
			},
		},
		Picks: []Pick{
			{Tool: "create_ticket_note", With: "ticket", And: "body"},
			{Tool: "create_ticket_link", With: "ticket", And: "kind"},
			{Tool: "update_ticket", With: "ticket"},
			{Tool: "create_ticket"},
		},
	}
}

/*
saveContact is the tool dimmi_save_contact.
*/
func saveContact() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_contact", Title: "Save a customer",
			Use: "Adds a customer or lead, or changes one. With contact it changes that one's details, " +
				"attributes, tags, notes or company; without it, it adds one. Only fields sent change.",
			Returns: "the contact.",
			Params: map[string]string{
				"contact": "Id of the contact to change (ctc_...). Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_contact", With: "contact"},
			{Tool: "create_contact"},
		},
	}
}

/*
saveSavedReply is the tool dimmi_save_saved_reply.
*/
func saveSavedReply() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_saved_reply", Title: "Save a saved reply",
			Use: "Keeps text the team inserts instead of typing it again. With saved_reply it changes that one; " +
				"without it, it adds one from title and body. Personal unless shared is true.",
			Returns: "the saved reply.",
			Params: map[string]string{
				"saved_reply": "Id of the saved reply to change (rpl_...). Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_saved_reply", With: "saved_reply"},
			{Tool: "create_saved_reply"},
		},
	}
}

/*
saveOperatorRoutine is the tool dimmi_save_operator_routine.
*/
func saveOperatorRoutine() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_operator_routine", Title: "Save an Operator routine",
			Use: "Puts Operator on a clock: a prompt it runs daily, weekly, monthly, on a cron or once, " +
				"leaving suggestions the team reviews. With routine it changes that one, pauses it or " +
				"resumes it; without it, it creates one.",
			Returns: "the routine with its next runs.",
			Next: []string{
				"dimmi_run_operator_routine: try it now with dry_run=true",
			},
			Params: map[string]string{
				"routine": "Id of the routine to change (ort_...). Leave out to create one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_operator_routine", With: "routine"},
			{Tool: "create_operator_routine"},
		},
	}
}

/*
askOperator is the tool dimmi_ask_operator.
*/
func askOperator() Blend {
	return Blend{
		Doc: Doc{
			Name: "ask_operator", Title: "Ask Operator",
			Use: "Asks Operator, the team's own agent inside dimmi, a question or gives it a task, and waits " +
				"for its answer; long work goes on by itself and the result says where to read it. It " +
				"can dig through conversations, reports, connected code and knowledge, " +
				"and propose changes for review. It can open the customer's product to write a help article " +
				"with screenshots: read dimmi_guide with topic screenshots_and_videos first. It makes no " +
				"videos when asked from here; people ask for those in dimmi. Without thread it goes " +
				"on with your latest thread, or the one about conversation_id. Every question spends the workspace's " +
				"AI budget, so answer from the other tools when they are enough.",
			Returns: "Operator's answer and the suggestions it made.",
			Next: []string{
				"dimmi_ask_operator: send the thread back with a follow-up, and it remembers the rest",
				"dimmi_list_operator_suggestions: review what it proposed",
			},
			Params: map[string]string{
				"thread": "Id of the Operator thread to go on with (opt_...), from an earlier answer.",
				"fresh":  "true starts a new thread instead of going on with the latest.",
			},
		},
		Later: "Operator is still working and goes on by itself. Do not ask again. Read its answer in a minute with " +
			"dimmi_get_record and the thread's id; it is there once the last message is Operator's. Without the id, " +
			"dimmi_list_workspace_items with kind=operator_threads lists the latest thread first.",
		Picks: []Pick{
			{Tool: "ask_operator", With: "thread"},
			{Tool: "ask_operator", First: &First{
				Tool: "create_operator_thread", Keep: []string{"conversation_id", "fresh"}, Into: "thread",
			}},
		},
	}
}

/*
saveFeatureRequest is the tool dimmi_save_feature_request.
*/
func saveFeatureRequest() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_feature_request", Title: "Save a feature request",
			Use: "Posts a feature request on the public board, or works on one. With post it changes that one: " +
				"its status, board, text or moderation, or merges it into another; with post and body it " +
				"comments on it, and with post and contact_id it votes for a customer. With conversation it " +
				"records what that customer asked for, on an existing request (post_id) or a new one. With " +
				"help_center it posts a new one. There is no draft: people see it at once. Look for the same " +
				"request first with dimmi_list_help_center_content.",
			Returns: "the feature request, or the comment, vote or link.",
			Params: map[string]string{
				"post": "Id of the feature request to change (fbp_...). Leave out to post one.",
				"help_center": "Id of the help center (hc_...) for a new request. Leave out when changing " +
					"one.",
				"conversation": "Id or number of the conversation the customer asked in (conv_... or 1042).",
			},
		},
		Picks: []Pick{
			{Tool: "create_conversation_feedback_post", With: "conversation"},
			{Tool: "create_feedback_post_comment", With: "post", And: "body"},
			{Tool: "create_feedback_post_vote", With: "post", And: "contact_id"},
			{Tool: "update_feedback_post", With: "post"},
			{Tool: "create_help_center_feedback_post"},
		},
	}
}

/*
updateConversation is the tool dimmi_update_conversation.
*/
func updateConversation() Blend {
	return Blend{
		Doc: Doc{
			Name: "update_conversation", Title: "Update a conversation",
			Use: "Changes several things on a conversation in one step: status (close, reopen, snooze), assignee, " +
				"team, priority, subject, inbox, tags, spam and your unread mark. With values it sets the " +
				"conversation's attributes instead. Fields left out stay; if one fails nothing changes. Nothing " +
				"here reaches the customer: to answer them use dimmi_reply_to_conversation.",
			Returns: "the conversation as it is now, and meta.changed with the fields that changed.",
			Params: map[string]string{
				"values": "The conversation's attributes to set, by key; null clears one. Send them on their own. " +
					"dimmi_list_workspace_items with kind=conversation_attributes lists the keys.",
			},
		},
		Picks: []Pick{
			{Tool: "set_conversation_attribute_values", With: "conversation", And: "values"},
			{Tool: "update_conversation"},
		},
	}
}

/*
mergeRecords is the tool dimmi_merge_records.
*/
func mergeRecords() Blend {
	return Blend{
		Doc: Doc{
			Name: "merge_records", Title: "Merge duplicates",
			Use: "Folds doubles into one: the customer source_id into contact, or the conversations source_ids " +
				"into conversation. What the doubles held moves over, and it cannot be undone, so show the " +
				"person which one stays. dimmi_list_workspace_items with kind=customer_duplicates finds " +
				"customers who may be the same.",
			Returns: "the record that stays.",
			Params: map[string]string{
				"contact":      "Id of the customer who stays (ctc_...).",
				"source_id":    "Id of the double to fold into that customer (ctc_...).",
				"conversation": "Id or number of the conversation that stays (conv_... or 1042).",
			},
		},
		Picks: []Pick{
			{Tool: "merge_contact", With: "contact"},
			{Tool: "merge_conversation", With: "conversation"},
		},
	}
}

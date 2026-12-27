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
				"dimmi_publish_content. Check dimmi_search_knowledge first so nothing is written twice.",
			Returns: "the article with its id and lock_version.",
			Next: []string{
				"dimmi_publish_content: put it live once the person has read it",
			},
			Params: map[string]string{
				"article":     "Id of the article to change (art_...). Leave out to write a new one.",
				"help_center": "Id of the help center (hc_...) for a new article. Leave out when changing one.",
				"slug": "The part of the address that names it, such as refund-policy. Made from the " +
					"title when left out.",
			},
		},
		Picks: []Pick{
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
				"changes that one; without it, it adds one to help_center. There is no draft: readers see it " +
				"at once.",
			Returns: "the collection.",
			Params: map[string]string{
				"collection": "Id of the collection to change (col_...). Leave out to add a new one.",
				"help_center": "Id of the help center (hc_...) for a new collection. Leave out when changing " +
					"one.",
			},
		},
		Picks: []Pick{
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
			Use: "Puts the saved working copy of one thing live: an article or a changelog entry for " +
				"readers, or a procedure for the AI agent. Send exactly one of article, entry or procedure. " +
				"Show the person the final text first.",
			Returns: "what was published.",
			Params: map[string]string{
				"article":   "Id of the article to publish (art_...).",
				"entry":     "Id of the changelog entry to publish (cle_...).",
				"procedure": "Id of the procedure to publish (prc_...).",
			},
		},
		Picks: []Pick{
			{Tool: "publish_article", With: "article"},
			{Tool: "publish_changelog_entry", With: "entry"},
			{Tool: "publish_procedure", With: "procedure"},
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
			Use: "Takes one thing down and keeps it as a draft: an article or a changelog entry from " +
				"readers, or a procedure from the AI agent. Nothing is deleted. Send exactly one of article, " +
				"entry or procedure.",
			Returns: "what was unpublished.",
			Params: map[string]string{
				"article":   "Id of the article to take down (art_...).",
				"entry":     "Id of the changelog entry to take down (cle_...), or whose schedule to cancel.",
				"procedure": "Id of the procedure to take from the AI agent (prc_...).",
			},
		},
		Picks: []Pick{
			{
				Tool: "update_article", With: "article", Keep: []string{"article"},
				Fixed: map[string]any{"status": "draft"},
			},
			{Tool: "unpublish_changelog_entry", With: "entry"},
			{Tool: "unpublish_procedure", With: "procedure"},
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
				"assignee, priority; without it, it creates one from type_id and title. Find types and " +
				"states with dimmi_list_workspace_items.",
			Returns: "the ticket with its reference, such as T-482.",
			Params: map[string]string{
				"ticket":  "Id or reference of the ticket to change (tkt_... or T-482). Leave out to create one.",
				"type_id": "Id of the ticket type (tktt_...). A new ticket needs one.",
			},
		},
		Picks: []Pick{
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
				"for its answer. It can dig through conversations, reports, connected code and knowledge, " +
				"and propose changes for review. Without thread it goes on with your latest thread, or the " +
				"one about conversation_id. Every question spends the workspace's AI budget, so answer from " +
				"the other tools when they are enough.",
			Returns: "Operator's answer and the suggestions it made.",
			Next: []string{
				"dimmi_list_operator_suggestions: review what it proposed",
			},
			Params: map[string]string{
				"thread": "Id of the Operator thread to go on with (opt_...), from an earlier answer.",
				"fresh":  "true starts a new thread instead of going on with the latest.",
			},
		},
		Picks: []Pick{
			{Tool: "ask_operator", With: "thread"},
			{Tool: "ask_operator", First: &First{
				Tool: "create_operator_thread", Keep: []string{"conversation_id", "fresh"}, Into: "thread",
			}},
		},
	}
}

/*
|--------------------------------------------------------------------------
| The Everyday Tools That Build
|--------------------------------------------------------------------------
|
| The blends that make what runs by itself or goes to many people at
| once: workflows, series, broadcasts and AI agents, the tests that try
| them, and the small items they lean on. Each one saves a working copy.
| It runs or reaches anyone only through publishing or sending, which the
| person approves each time.
|
*/

package mcpserver

/*
automationBlends are the tools that build automations and what they use.
*/
func automationBlends() []Blend {
	return []Blend{
		saveWorkflow(),
		saveSeries(),
		saveBroadcast(),
		sendBroadcast(),
		saveAIAgent(),
		saveWorkspaceItem(),
		saveTest(),
		runTests(),
	}
}

/*
saveWorkflow is the tool dimmi_save_workflow. The arguments that change
what already runs are not offered, so a save only touches the draft.
*/
func saveWorkflow() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_workflow", Title: "Save a workflow draft",
			Use: "Builds a workflow, the steps dimmi runs when something happens in a conversation. Without " +
				"workflow it starts a draft from a trigger or a whole spec; with it, it saves that one's " +
				"working copy. Read dimmi_guide with topic workflows first: it lists every trigger, step and " +
				"path. Nothing runs differently until dimmi_publish_content.",
			Returns: "the workflow with its spec, lock_version and what publishing would refuse.",
			Next: []string{
				"dimmi_save_test and dimmi_run_tests: try it with a simulated customer",
				"dimmi_publish_content: put it live once the person agrees",
			},
			Params: map[string]string{
				"workflow": "Id of the workflow to change (wf_...). Leave out to start a new one.",
				"trigger": "What starts a new workflow, a trigger key from dimmi_guide topic workflows, such as " +
					"conversation.first_message. It never changes later. Leave out when spec is sent.",
				"spec": "The whole definition as JSON, in the shape dimmi_guide topic workflows describes. To " +
					"change a workflow, read it with dimmi_get_record and send its spec back edited.",
			},
		},
		Picks: []Pick{
			{Tool: "update_workflow", With: "workflow", Risk: new(RiskWrite), Keep: []string{
				"name", "description", "spec", "lock_version",
			}},
			{Tool: "create_workflow"},
		},
	}
}

/*
saveSeries is the tool dimmi_save_series.
*/
func saveSeries() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_series", Title: "Save a series draft",
			Use: "Builds a series, messages and steps people travel over days or weeks. Without series it " +
				"starts a draft from a name, a subject and, best, a whole spec; with it, it saves that one's " +
				"working copy and settings. When changing one, send every setting as dimmi_get_record returned " +
				"it: one left out is cleared, except spec. Read dimmi_guide with topic series first. Nothing " +
				"is sent until dimmi_publish_content.",
			Returns: "the series with its spec and lock_version.",
			Next: []string{
				"dimmi_publish_content: put it live once the person has read every message",
			},
			Params: map[string]string{
				"series":       "Id of the series to change (srs_...). Leave out to start a new one.",
				"subject":      "contact for people, company for accounts. Needed for a new series; never changes.",
				"lock_version": "The lock_version you read. Needed when changing a series.",
				"spec": "The whole definition as JSON, in the shape dimmi_guide topic series describes. Give " +
					"each new step an id of your own, and never change an existing one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_series", With: "series"},
			{Tool: "create_series"},
		},
	}
}

/*
saveBroadcast is the tool dimmi_save_broadcast.
*/
func saveBroadcast() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_broadcast", Title: "Save a broadcast draft",
			Use: "Writes a broadcast, one message to many customers. Without broadcast it starts a draft from a " +
				"name and a channel only; with it, it saves the message, who gets it, the sender and the " +
				"schedule, only the fields sent. Nobody gets it until dimmi_send_broadcast.",
			Returns: "the draft broadcast.",
			Next: []string{
				"dimmi_estimate_broadcast: see how many people it would reach",
				"dimmi_test_broadcast: send one copy to the person first",
				"dimmi_send_broadcast: send it once the person agrees",
			},
			Params: map[string]string{
				"broadcast": "Id of the draft to change (bcst_...). Leave out to start a new one, which takes a " +
					"name and a channel.",
				"channel": "For a new one: email, chat (a Messenger conversation), post (a card in the " +
					"Messenger) or slack (customers' Slack channels). It never changes later.",
			},
		},
		Picks: []Pick{
			{Tool: "update_broadcast", With: "broadcast"},
			{Tool: "create_broadcast"},
		},
	}
}

/*
sendBroadcast is the tool dimmi_send_broadcast.
*/
func sendBroadcast() Blend {
	return Blend{
		Doc: Doc{
			Name: "send_broadcast", Title: "Send a broadcast",
			Use: "Sends a broadcast now or holds it for its schedule, after checking everything it needs. It " +
				"reaches real people and cannot be taken back. While it is going out, action=pause holds " +
				"everyone still queued and action=resume sends it on. Show the person the message and the count " +
				"from dimmi_estimate_broadcast first.",
			Returns: "the broadcast with its new status.",
			Params: map[string]string{
				"broadcast": "Id of the broadcast (bcst_...).",
				"action":    "send, or pause or resume one that is going out.",
			},
		},
		By: "action",
		Picks: []Pick{
			{Tool: "send_broadcast", Kind: "send"},
			{Tool: "pause_broadcast", Kind: "pause"},
			{Tool: "resume_broadcast", Kind: "resume"},
		},
	}
}

/*
saveAIAgent is the tool dimmi_save_ai_agent.
*/
func saveAIAgent() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_ai_agent", Title: "Save an AI agent draft",
			Use: "Sets up an AI agent that answers customers. Without agent it starts a draft from a name; " +
				"with it, it saves that one's guidance, tone, knowledge, handover and placement, only the " +
				"fields sent. Customers see no change until dimmi_publish_content.",
			Returns: "the agent with its draft and lock_version.",
			Next: []string{
				"dimmi_preview_ai_agent: ask the draft what a customer would",
				"dimmi_publish_content: put it live once the person agrees",
			},
			Params: map[string]string{
				"agent": "Id of the AI agent to change (aia_...). Leave out to start a new one, which takes a " +
					"name and a template.",
			},
		},
		Picks: []Pick{
			{Tool: "update_ai_agent", With: "agent"},
			{Tool: "create_ai_agent"},
		},
	}
}

/*
saveWorkspaceItem is the tool dimmi_save_workspace_item.
*/
func saveWorkspaceItem() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_workspace_item", Title: "Save a workspace item",
			Use: "Adds one of the smaller things a team keeps, or changes one: a company, an audience, a saved " +
				"inbox view, a tag, a changelog label, or an internal note on a customer or company. To change " +
				"one, send its id in the argument named after it; without an id it adds one. Tags, changelog " +
				"labels and notes can only be added. Everything that uses an audience follows a change at once.",
			Returns: "the item with its id.",
			Params: map[string]string{
				"kind": "The kind of item to save.",
				"company": "Id of the company to change (cmp_...), or the note is about. Leave out to add a " +
					"company.",
				"contact":     "Id of the customer the note is about (ctc_...).",
				"audience":    "Id of the audience to change (audn_...). Leave out to add one.",
				"view":        "Id of the saved view to change (cvw_...). Leave out to add one.",
				"help_center": "Id of the help center (hc_...) whose changelog gets the label.",
				"name":        "The item's name.",
				"description": "What the item is for, at most 500 characters.",
				"color":       "The item's color.",
				"icon":        "One emoji, such as 📦.",
			},
		},
		By: "kind",
		Picks: []Pick{
			{Tool: "update_company", Kind: "company", With: "company"},
			{Tool: "create_company", Kind: "company"},
			{Tool: "update_audience", Kind: "audience", With: "audience"},
			{Tool: "create_audience", Kind: "audience"},
			{Tool: "update_conversation_view", Kind: "saved_view", With: "view"},
			{Tool: "create_conversation_view", Kind: "saved_view"},
			{Tool: "create_tag", Kind: "tag"},
			{Tool: "create_help_center_changelog_label", Kind: "changelog_label"},
			{Tool: "create_contact_note", Kind: "customer_note"},
			{Tool: "create_company_note", Kind: "company_note"},
		},
	}
}

/*
saveTest is the tool dimmi_save_test.
*/
func saveTest() Blend {
	return Blend{
		Doc: Doc{
			Name: "save_test", Title: "Save a test",
			Use: "Writes a test: a simulated customer and what must happen, kept to run again after every " +
				"change. Send exactly one of procedure, agent or workflow for what it tests. With test_case " +
				"(procedures) or simulation (agents and workflows) it changes that test; without, it adds one.",
			Returns: "the test.",
			Next:    []string{"dimmi_run_tests: run it"},
			Params: map[string]string{
				"procedure":  "Id of the procedure it tests (prc_...).",
				"agent":      "Id of the AI agent it tests (aia_...).",
				"workflow":   "Id of the workflow it tests (wf_...).",
				"test_case":  "Id of the procedure's test to change. Leave out to add one.",
				"simulation": "Id of the agent's or workflow's test to change. Leave out to add one.",
			},
		},
		Picks: []Pick{
			{Tool: "update_procedure_test_case", With: "procedure", And: "test_case"},
			{Tool: "create_procedure_test_case", With: "procedure"},
			{Tool: "update_ai_agent_simulation", With: "agent", And: "simulation"},
			{Tool: "create_ai_agent_simulation", With: "agent"},
			{Tool: "update_workflow_simulation", With: "workflow", And: "simulation"},
			{Tool: "create_workflow_simulation", With: "workflow"},
		},
	}
}

/*
runTests is the tool dimmi_run_tests.
*/
func runTests() Blend {
	return Blend{
		Doc: Doc{
			Name: "run_tests", Title: "Run tests",
			Use: "Runs the saved tests of one procedure, AI agent or workflow. Nothing reaches a customer and no " +
				"action runs. Send exactly one of procedure, agent or workflow. Every run uses real models and " +
				"spends the workspace's AI budget.",
			Returns: "each test with its verdict and what happened on the way.",
			Params: map[string]string{
				"procedure":      "Id of the procedure to test (prc_...).",
				"agent":          "Id of the AI agent to test (aia_...).",
				"workflow":       "Id of the workflow to test (wf_...).",
				"test_case_ids":  "For a procedure: the tests to run; leave out for all of them.",
				"simulation_ids": "For an agent or a workflow: the tests to run; leave out for all of them.",
			},
		},
		Later: "The tests are still running and go on by themselves. Do not start them again. Read their " +
			"verdicts in a few minutes with dimmi_list_workspace_items: kind procedure_tests, " +
			"ai_agent_test_runs or workflow_test_runs.",
		Picks: []Pick{
			{Tool: "run_procedure_test_case", With: "procedure", Keep: []string{"test_case_ids"}},
			{Tool: "run_ai_agent_simulations", With: "agent", Keep: []string{"simulation_ids", "version"}},
			{Tool: "run_workflow_simulations", With: "workflow", Keep: []string{"simulation_ids", "version"}},
		},
	}
}

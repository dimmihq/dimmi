/*
|--------------------------------------------------------------------------
| Public ID Prefixes
|--------------------------------------------------------------------------
|
| Rows are keyed by UUIDv7, but clients only ever see public ids such as
| usr_01jc...: a prefix naming the kind of thing, then the UUID in
| Crockford base32. The prefix makes a pasted id readable and lets the
| server refuse an id of the wrong kind before any query, as 404.
|
| Every prefix of the product is listed here, those of tables other
| areas will build and those reserved for tables nobody builds yet
| included, so a new table can never take a prefix another one owns or
| will own. Registering them all is part of boot; a clash stops it.
|
*/

package models

import (
	"errors"
	"slices"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
Prefix names the kind of row a public id points at.
*/
type Prefix string

/*
The prefixes of the account tables and of the tables other parts of the
product read here.
*/
const (
	PrefixWidget             Prefix = "wgt"
	PrefixWidgetSession      Prefix = "wss"
	PrefixUser               Prefix = "usr"
	PrefixWorkspace          Prefix = "ws"
	PrefixOrganization       Prefix = "org"
	PrefixMember             Prefix = "mem"
	PrefixTeam               Prefix = "team"
	PrefixInvitation         Prefix = "inv"
	PrefixSession            Prefix = "ses"
	PrefixPersonalToken      Prefix = "tok"
	PrefixAuditLog           Prefix = "aud"
	PrefixOAuthIdentity      Prefix = "idn"
	PrefixSecurityEvent      Prefix = "sev"
	PrefixOneTimeToken       Prefix = "ott"
	PrefixPasswordReset      Prefix = "prs"
	PrefixAuthFactor         Prefix = "fac"
	PrefixOAuthGrant         Prefix = "ogr"
	PrefixOAuthClient        Prefix = "ocl"
	PrefixWorkspaceDomain    Prefix = "dom"
	PrefixSSOConnection      Prefix = "ssoc"
	PrefixOrganizationDomain Prefix = "odom"
	PrefixRole               Prefix = "rol"
	PrefixUserDevice         Prefix = "dev"
	PrefixIdentitySecret     Prefix = "isk"
	PrefixNotification       Prefix = "ntf"
	PrefixPushSubscription   Prefix = "psub"
	PrefixDestination        Prefix = "ndst"
)

/*
The prefixes of the shared inbox's tables.
*/
const (
	PrefixInbox              Prefix = "inbox"
	PrefixChannelConnection  Prefix = "chn"
	PrefixChannelRoom        Prefix = "chr"
	PrefixWhatsAppTemplate   Prefix = "wtp"
	PrefixContact            Prefix = "ctc"
	PrefixCompany            Prefix = "cmp"
	PrefixConversation       Prefix = "conv"
	PrefixMessage            Prefix = "msg"
	PrefixAttachment         Prefix = "att"
	PrefixTag                Prefix = "tag"
	PrefixSavedReply         Prefix = "rpl"
	PrefixContactIdentity    Prefix = "cid"
	PrefixContactNote        Prefix = "cnt"
	PrefixRedactionRule      Prefix = "rxr"
	PrefixContactErasure     Prefix = "ces"
	PrefixContactExport      Prefix = "exp"
	PrefixConversationView   Prefix = "cvw"
	PrefixDraft              Prefix = "drf"
	PrefixDataExport         Prefix = "dex"
	PrefixConversationRating Prefix = "crt"
	PrefixImport             Prefix = "imp"
	PrefixMigration          Prefix = "mig"
)

/*
The prefixes of the email channel's tables.
*/
const (
	PrefixEmailDomain      Prefix = "edm"
	PrefixEmailAddress     Prefix = "ema"
	PrefixInboundEmail     Prefix = "ibm"
	PrefixOutboundEmail    Prefix = "obm"
	PrefixEmailSuppression Prefix = "sup"
	PrefixEmailSignature   Prefix = "sig"
	PrefixEmailAddressTest Prefix = "eat"
)

/*
The prefixes of outbound webhooks and of the events they carry.
*/
const (
	PrefixWebhookEndpoint Prefix = "whk"
	PrefixWebhookDelivery Prefix = "whd"
	PrefixWebhookAttempt  Prefix = "wha"
	PrefixWebhookEvent    Prefix = "evt"
)

/*
The prefixes of the integrations' tables: an installation of a tool
account and a member's own grant on it.
*/
const (
	PrefixIntegrationInstallation Prefix = "itg"
	PrefixIntegrationMemberGrant  Prefix = "itu"
)

/*
PrefixNotificationDelivery names a line of the notification delivery
log.
*/
const PrefixNotificationDelivery Prefix = "ndlv"

/*
PublicIDEntry is one row of the catalog: a prefix and the table it
names. The table of a reserved prefix starts with "reserved: ".
*/
type PublicIDEntry struct {
	Prefix Prefix
	Table  string
}

/*
PublicID returns the public id of a row of the kind.
*/
func PublicID(prefix Prefix, id ids.UUID) string {
	return ids.Encode(string(prefix), id)
}

/*
RegisterPublicIDs adds every prefix of the catalog to the registry, the
reserved ones included, and reports every prefix already taken.
*/
func RegisterPublicIDs(registry *ids.Registry) error {
	var errs []error

	for _, entry := range PublicIDCatalog() {
		errs = append(errs, registry.Register(string(entry.Prefix), entry.Table))
	}

	return errors.Join(errs...)
}

/*
PublicIDCatalog lists every prefix with the table it names, area by
area, then the prefixes reserved for tables that do not exist yet.
*/
func PublicIDCatalog() []PublicIDEntry {
	return slices.Concat(
		accountPublicIDs(), inboxPublicIDs(), channelPublicIDs(), assistantPublicIDs(), helpCenterPublicIDs(),
		platformPublicIDs(), billingPublicIDs(), changelogPublicIDs(), feedbackPublicIDs(), engagePublicIDs(),
		workflowPublicIDs(), broadcastPublicIDs(), seriesPublicIDs(), ticketPublicIDs(), reservedPublicIDs(),
	)
}

/*
accountPublicIDs lists the prefixes of accounts, workspaces and sign-in.
*/
func accountPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixUser, "users"},
		{PrefixWorkspace, "workspaces"},
		{PrefixOrganization, "organizations"},
		{PrefixMember, "workspace_members"},
		{PrefixTeam, "teams"},
		{PrefixRole, "roles"},
		{PrefixSSOConnection, "sso_connections"},
		{PrefixOrganizationDomain, "organization_domains"},
		{PrefixInvitation, "invitations"},
		{PrefixSession, "sessions"},
		{PrefixPersonalToken, "personal_access_tokens"},
		{PrefixAuditLog, "audit_logs"},
		{PrefixOAuthIdentity, "oauth_identities"},
		{PrefixSecurityEvent, "security_events"},
		{PrefixOneTimeToken, "one_time_tokens"},
		{PrefixPasswordReset, "password_reset_tokens"},
		{PrefixAuthFactor, "user_auth_factors"},
		{PrefixOAuthGrant, "oauth_grants"},
		{PrefixOAuthClient, "oauth_clients"},
		{"oar", "oauth_authorization_requests"},
		{"odr", "oauth_device_codes"},
	}
}

/*
inboxPublicIDs lists the prefixes of the shared inbox: its tables, the
contact exports and the events it records.
*/
func inboxPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixInbox, "inboxes"},
		{PrefixChannelConnection, "channel_connections"},
		{PrefixContact, "contacts"},
		{PrefixCompany, "companies"},
		{PrefixConversation, "conversations"},
		{PrefixMessage, "messages"},
		{PrefixAttachment, "attachments"},
		{PrefixTag, "tags"},
		{PrefixSavedReply, "saved_replies"},
		{PrefixContactIdentity, "contact_identities"},
		{PrefixContactNote, "customer_notes"},
		{PrefixRedactionRule, "redaction_rules"},
		{PrefixContactErasure, "contact_erasures"},
		{PrefixConversationView, "conversation_views"},
		{PrefixDraft, "conversation_drafts"},
		{PrefixContactExport, "contact_exports"},
		{PrefixDataExport, "data_exports"},
		{PrefixConversationRating, "conversation_ratings"},
		{PrefixWebhookEvent, "events"},
	}
}

/*
channelPublicIDs lists the prefixes of the messenger widget, email and
chat app channels, and notifications.
*/
func channelPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{"wgt", "widget_settings"},
		{"wss", "widget_sessions"},
		{PrefixIdentitySecret, "identity_secrets"},
		{PrefixEmailSignature, "email_signatures"},
		{PrefixEmailDomain, "email_domains"},
		{PrefixEmailAddress, "email_addresses"},
		{PrefixInboundEmail, "inbound_emails"},
		{PrefixOutboundEmail, "outbound_emails"},
		{PrefixEmailSuppression, "email_suppressions"},
		{PrefixEmailAddressTest, "email_address_tests"},
		{PrefixChannelRoom, "channel_rooms"},
		{"cml", "channel_member_links"},
		{"cie", "channel_inbound_events"},
		{PrefixWhatsAppTemplate, "whatsapp_templates"},
		{PrefixNotification, "notifications"},
		{PrefixPushSubscription, "push_subscriptions"},
		{PrefixDestination, "notification_destinations"},
		{PrefixNotificationDelivery, "notification_deliveries"},
	}
}

/*
assistantPublicIDs lists the prefixes of the AI agent, its actions and
Operator.
*/
func assistantPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixAiAgent, "ai_agents"},
		{PrefixAiAgentVersion, "ai_agent_versions"},
		{PrefixAiAgentTestCase, "ai_agent_test_cases"},
		{PrefixAiAgentTestCaseRun, "ai_agent_test_case_runs"},
		{PrefixAiProviderKey, "ai_provider_keys"},
		{PrefixAiRun, "ai_runs"},
		{PrefixAiRunStep, "ai_run_steps"},
		{PrefixAiActionConnection, "ai_action_connections"},
		{PrefixAiAction, "ai_actions"},
		{PrefixAiActionVersion, "ai_action_versions"},
		{PrefixProductConnection, "product_connections"},
		{PrefixArticleCapture, "article_captures"},
		{PrefixAiActionCall, "ai_action_calls"},
		{PrefixOperatorThread, "operator_threads"},
		{PrefixOperatorMessage, "operator_messages"},
		{PrefixOperatorChangeset, "operator_changesets"},
		{PrefixOperatorMemory, "operator_memories"},
		{PrefixOperatorRoutine, "operator_routines"},
		{PrefixOperatorRoutineRun, "operator_routine_runs"},
	}
}

/*
The prefixes of the AI agent's and Operator's tables.
*/
const (
	PrefixAiAgent            Prefix = "aia"
	PrefixAiAgentVersion     Prefix = "aiav"
	PrefixAiAgentTestCase    Prefix = "aias"
	PrefixAiAgentTestCaseRun Prefix = "aiar"
	PrefixAiProviderKey      Prefix = "aik"
	PrefixAiRun              Prefix = "air"
	PrefixAiRunStep          Prefix = "ais"
	PrefixAiActionConnection Prefix = "acn"
	PrefixAiAction           Prefix = "aac"
	PrefixAiActionVersion    Prefix = "aacv"
	PrefixProductConnection  Prefix = "pcn"
	PrefixArticleCapture     Prefix = "acap"
	PrefixAiActionCall       Prefix = "aax"
	PrefixOperatorThread     Prefix = "opt"
	PrefixOperatorMessage    Prefix = "opm"
	PrefixOperatorChangeset  Prefix = "opc"
	PrefixOperatorMemory     Prefix = "opy"
	PrefixOperatorRoutine    Prefix = "ort"
	PrefixOperatorRoutineRun Prefix = "orr"
)

/*
The prefixes of the help center's tables.
*/
const (
	PrefixHelpCenter      Prefix = "hc"
	PrefixCollection      Prefix = "col"
	PrefixKnowledgeSource Prefix = "ks"
	PrefixArticle         Prefix = "art"
	PrefixArticleVersion  Prefix = "artv"
	PrefixHelpCenterTheme Prefix = "thm"
)

/*
helpCenterPublicIDs lists the prefixes of the help center, its
knowledge sources and the documentation sync.
*/
func helpCenterPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixHelpCenter, "help_centers"},
		{PrefixCollection, "collections"},
		{PrefixArticle, "articles"},
		{PrefixArticleVersion, "article_versions"},
		{"sug", "article_suggestions"},
		{"sugb", "article_suggestion_batches"},
		{"hcd", "help_center_domains"},
		{PrefixHelpCenterTheme, "help_center_themes"},
		{"rdr", "help_center_redirects"},
		{"ast", "help_center_assets"},
		{PrefixKnowledgeSource, "knowledge_sources"},
		{"ksr", "knowledge_sync_runs"},
		{"kd", "knowledge_documents"},
		{"kc", "knowledge_chunks"},
		{"ghc", "github_connections"},
		{"ghr", "github_repositories"},
		{"dss", "docs_sync_sources"},
		{"dsr", "docs_sync_runs"},
		{"asr", "article_source_refs"},
	}
}

/*
platformPublicIDs lists the prefixes of webhooks, self-hosting,
importers and integrations.
*/
func platformPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixWebhookEndpoint, "webhook_endpoints"},
		{PrefixWebhookDelivery, "webhook_deliveries"},
		{PrefixWebhookAttempt, "webhook_delivery_attempts"},
		{"bak", "backups"},
		{"iex", "data_exports"},
		{PrefixImport, "imports"},
		{"impr", "import_runs"},
		{"impm", "import_mappings"},
		{"impf", "import_files"},
		{PrefixMigration, "migrations"},
		{"migr", "migration_records"},
		{PrefixIntegrationInstallation, "integration_installations"},
		{PrefixIntegrationMemberGrant, "integration_member_grants"},
	}
}

/*
PrefixBillingPaymentMethod is the prefix of a saved card.
*/
const PrefixBillingPaymentMethod Prefix = "bpm"

/*
PrefixBillingInvoice is the prefix of a workspace's invoice.
*/
const PrefixBillingInvoice Prefix = "bivc"

/*
billingPublicIDs lists the prefixes of cloud billing.
*/
func billingPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{"ba", "billing_accounts"},
		{PrefixBillingPaymentMethod, "billing_payment_methods"},
		{"bch", "billing_charges"},
		{PrefixBillingInvoice, "billing_invoices"},
		{"bge", "billing_gateway_events"},
		{"ul", "usage_ledger"},
		{"ivc", "invoices_cache"},
		{"cg", "credit_grants"},
		{"bd", "billing_disputes"},
		{"bpa", "billing_program_applications"},
		{"bri", "billing_reconciliation_issues"},
		{"ent", "entitlement_overrides"},
	}
}

/*
The prefixes of the changelog's tables.
*/
const (
	PrefixChangelogEntry      Prefix = "cle"
	PrefixChangelogLabel      Prefix = "cll"
	PrefixChangelogSubscriber Prefix = "csub"
)

/*
changelogPublicIDs lists the prefixes of the changelog.
*/
func changelogPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{"clg", "changelogs"},
		{PrefixChangelogEntry, "changelog_entries"},
		{PrefixChangelogLabel, "changelog_labels"},
		{PrefixChangelogSubscriber, "changelog_subscribers"},
		{"clm", "changelog_mailings"},
		{"cls", "changelog_sources"},
		{"cgn", "changelog_generations"},
	}
}

/*
The prefixes of feature requests and their comments.
*/
const (
	PrefixFeedbackPost    Prefix = "fbp"
	PrefixFeedbackComment Prefix = "fbc"
	PrefixFeedbackBoard   Prefix = "fbd"
)

/*
feedbackPublicIDs lists the prefixes of feedback boards and the
roadmap portal.
*/
func feedbackPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixFeedbackBoard, "feedback_boards"},
		{"fbct", "feedback_categories"},
		{"fbs", "feedback_statuses"},
		{PrefixFeedbackPost, "feedback_posts"},
		{"fbv", "feedback_votes"},
		{PrefixFeedbackComment, "feedback_comments"},
		{"fbr", "feedback_requests"},
		{"fbm", "feedback_post_merges"},
		{"fbsb", "feedback_subscriptions"},
		{"fbu", "feedback_post_updates"},
		{"fbn", "feedback_notifications"},
		{"fbsg", "feedback_suggestions"},
		{"fbi", "feedback_imports"},
		{"pts", "portal_sessions"},
		{"psi", "portal_sign_ins"},
	}
}

/*
The prefixes of workflows, their schedules, the procedures dimmi
follows and saved audiences.
*/
const (
	PrefixWorkflow        Prefix = "wf"
	PrefixWorkflowVersion Prefix = "wfv"
	PrefixWorkflowRun     Prefix = "wfr"
	PrefixWorkflowSim     Prefix = "wfs"
	PrefixWorkflowSimRun  Prefix = "wfsr"
	PrefixSchedule        Prefix = "sch"
	PrefixSLAPolicy       Prefix = "sla"
	PrefixProcedure       Prefix = "prc"
	PrefixProcedureVer    Prefix = "prcv"
	PrefixProcedureTest   Prefix = "prct"
	PrefixAudience        Prefix = "audn"
	PrefixAttribute       Prefix = "atd"
	PrefixEvent           Prefix = "edf"
	PrefixAIAttribute     Prefix = "aica"
)

/*
workflowPublicIDs lists the prefixes of workflows, their runs, office
hours schedules, service level policies, procedures, saved
audiences, and attribute and event definitions.
*/
func workflowPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixWorkflow, "workflows"},
		{PrefixWorkflowVersion, "workflow_versions"},
		{PrefixWorkflowRun, "workflow_runs"},
		{PrefixWorkflowSim, "workflow_simulations"},
		{PrefixWorkflowSimRun, "workflow_simulation_runs"},
		{PrefixSchedule, "schedules"},
		{PrefixSLAPolicy, "sla_policies"},
		{PrefixProcedure, "procedures"},
		{PrefixProcedureVer, "procedure_versions"},
		{PrefixProcedureTest, "procedure_test_cases"},
		{PrefixAudience, "audiences"},
		{PrefixAttribute, "attribute_definitions"},
		{PrefixEvent, "event_definitions"},
		{PrefixAIAttribute, "ai_conversation_attributes"},
	}
}

/*
The prefixes of tickets, their setup, links and history, the issues
and engineering incidents behind them, and service level clocks.
*/
const (
	PrefixTicket            Prefix = "tkt"
	PrefixTicketType        Prefix = "tktt"
	PrefixTicketField       Prefix = "tktf"
	PrefixTicketState       Prefix = "tkts"
	PrefixTicketLink        Prefix = "tktl"
	PrefixTicketEvent       Prefix = "tkte"
	PrefixTicketIssue       Prefix = "tkti"
	PrefixSLAClock          Prefix = "slac"
	PrefixTicketImport      Prefix = "tkim"
	PrefixTrackerSuggestion Prefix = "trks"
)

/*
ticketPublicIDs lists the prefixes of tickets and what hangs off them.
*/
func ticketPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixTicket, "tickets"},
		{PrefixTicketType, "ticket_types"},
		{PrefixTicketField, "ticket_fields"},
		{PrefixTicketState, "ticket_states"},
		{PrefixTicketLink, "ticket_links"},
		{PrefixTicketEvent, "ticket_events"},
		{PrefixTicketIssue, "ticket_issues"},
		{PrefixSLAClock, "sla_clocks"},
		{PrefixTicketImport, "ticket_imports"},
		{PrefixTrackerSuggestion, "tracker_suggestions"},
	}
}

/*
engagePublicIDs lists the prefixes of announcements and surveys.
*/
func engagePublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{"seg", "segments"},
		{"ann", "announcements"},
		{"svy", "surveys"},
		{"svq", "survey_questions"},
		{"svr", "survey_responses"},
		{"erc", "engage_receipts"},
		{"eas", "engage_assets"},
	}
}

/*
reservedPublicIDs lists the prefixes kept for tables that do not exist
yet, so no other table takes them in the meantime.
*/
func reservedPublicIDs() []PublicIDEntry {
	return []PublicIDEntry{
		{PrefixWorkspaceDomain, "reserved: workspace_domains"},
		{"brd", "reserved: brands"},
		{"lgh", "reserved: legal_holds"},
		{"ains", "reserved: app_installations"},
		{PrefixUserDevice, "reserved: user_devices"},
	}
}

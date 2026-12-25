/*
|--------------------------------------------------------------------------
| Actions
|--------------------------------------------------------------------------
|
| Every business action, built once at boot with exactly the services it
| uses. Controllers, jobs and commands call these, never build their own,
| so an action behaves the same whoever runs it.
|
*/

package app

import (
	"github.com/dimmihq/dimmi/framework/mailbox"

	"github.com/dimmihq/dimmi/app/actions/accesspolicy"
	"github.com/dimmihq/dimmi/app/actions/aiattributes"
	"github.com/dimmihq/dimmi/app/actions/assignment"
	"github.com/dimmihq/dimmi/app/actions/attributes"
	"github.com/dimmihq/dimmi/app/actions/audiences"
	"github.com/dimmihq/dimmi/app/actions/audit"
	"github.com/dimmihq/dimmi/app/actions/auth"
	"github.com/dimmihq/dimmi/app/actions/broadcasts"
	"github.com/dimmihq/dimmi/app/actions/changelog"
	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/actions/contactlists"
	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/email"
	"github.com/dimmihq/dimmi/app/actions/events"
	"github.com/dimmihq/dimmi/app/actions/factors"
	"github.com/dimmihq/dimmi/app/actions/feedback"
	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/identity"
	"github.com/dimmihq/dimmi/app/actions/importedteammates"
	"github.com/dimmihq/dimmi/app/actions/invitations"
	"github.com/dimmihq/dimmi/app/actions/issues"
	"github.com/dimmihq/dimmi/app/actions/knowledge"
	"github.com/dimmihq/dimmi/app/actions/knowledgesources"
	"github.com/dimmihq/dimmi/app/actions/memberimports"
	"github.com/dimmihq/dimmi/app/actions/members"
	"github.com/dimmihq/dimmi/app/actions/migrations"
	"github.com/dimmihq/dimmi/app/actions/notifications"
	"github.com/dimmihq/dimmi/app/actions/procedures"
	"github.com/dimmihq/dimmi/app/actions/ratings"
	"github.com/dimmihq/dimmi/app/actions/reports"
	"github.com/dimmihq/dimmi/app/actions/roles"
	"github.com/dimmihq/dimmi/app/actions/schedules"
	"github.com/dimmihq/dimmi/app/actions/series"
	"github.com/dimmihq/dimmi/app/actions/sla"
	"github.com/dimmihq/dimmi/app/actions/sso"
	"github.com/dimmihq/dimmi/app/actions/ssologin"
	"github.com/dimmihq/dimmi/app/actions/teams"
	"github.com/dimmihq/dimmi/app/actions/ticketimports"
	"github.com/dimmihq/dimmi/app/actions/ticketreports"
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/actions/tokens"
	"github.com/dimmihq/dimmi/app/actions/users"
	"github.com/dimmihq/dimmi/app/actions/webhooks"
	"github.com/dimmihq/dimmi/app/actions/workflows"
	"github.com/dimmihq/dimmi/app/actions/workflowsims"
	"github.com/dimmihq/dimmi/app/actions/workspaces"
	engine "github.com/dimmihq/dimmi/app/workflows"
)

/*
Actions holds the business actions.
*/
type Actions struct {
	Widget                  *WidgetActions
	Slack                   *SlackActions
	WhatsApp                *channels.WhatsApp
	Facebook                *channels.Social
	Instagram               *channels.Social
	CreateUser              *users.CreateUser
	CreateFirstUser         *users.CreateFirstUser
	OperatorAccounts        *users.OperatorAccounts
	UpdateProfile           *users.UpdateProfile
	UpdatePassword          *users.UpdatePassword
	UpdateAvatar            *users.UpdateAvatar
	DeleteAvatar            *users.DeleteAvatar
	RequestEmailChange      *users.RequestEmailChange
	ConfirmEmailChange      *users.ConfirmEmailChange
	PreviewAccountDeletion  *members.PreviewAccountDeletion
	DeleteAccount           *users.DeleteAccount
	CreateWorkspace         *workspaces.CreateWorkspace
	StartSession            *auth.StartSession
	CompletePrimaryAuth     *auth.CompletePrimaryAuth
	LoadMe                  *auth.LoadMe
	AttemptLogin            *auth.AttemptLogin
	RegisterUser            *auth.RegisterUser
	ListSessions            *auth.ListSessions
	EndSession              *auth.EndSession
	EndOtherSessions        *auth.EndOtherSessions
	SendEmailVerification   *auth.SendEmailVerification
	ResendEmailVerification *auth.ResendEmailVerification
	VerifyEmail             *auth.VerifyEmail
	SendPasswordResetLink   *auth.SendPasswordResetLink
	ResetPassword           *auth.ResetPassword
	SendMagicLink           *auth.SendMagicLink
	ConsumeMagicLink        *auth.ConsumeMagicLink
	StartAppSignIn          *auth.StartAppSignIn
	CompleteAppSignIn       *auth.CompleteAppSignIn
	ConfirmUser             *auth.ConfirmUser
	CheckConfirmation       *auth.CheckConfirmation
	SendConfirmCode         *auth.SendConfirmCode
	LinkOAuthIdentity       *auth.LinkOAuthIdentity
	HandleOAuthCallback     *auth.HandleOAuthCallback
	ListOAuthIdentities     *auth.ListOAuthIdentities
	UnlinkOAuthIdentity     *auth.UnlinkOAuthIdentity
	ResolveWorkspace        *workspaces.ResolveWorkspace
	UpdateWorkspace         *workspaces.UpdateWorkspace
	UpdateOnboarding        *workspaces.UpdateOnboarding
	UpdateLogo              *workspaces.UpdateLogo
	DeleteLogo              *workspaces.DeleteLogo
	ListMemberships         *workspaces.ListMemberships
	RepairWorkspaces        *workspaces.RepairWorkspaces
	ListMembers             *members.ListMembers
	ShowMember              *members.ShowMember
	UpdateMember            *members.UpdateMember
	CreateImportedTeammate  *importedteammates.CreateImportedTeammate
	ListAccessTeams         *members.ListAccessTeams
	StartTwoFactorReset     *members.StartTwoFactorReset
	CompleteTwoFactorReset  *members.CompleteTwoFactorReset
	ClearSignInLock         *members.ClearSignInLock
	LeaveWorkspace          *members.LeaveWorkspace
	TrashWorkspace          *workspaces.TrashWorkspace
	DeleteWorkspace         *workspaces.DeleteWorkspace
	RestoreWorkspace        *workspaces.RestoreWorkspace
	EnsureWorkspaceHasOwner *members.EnsureWorkspaceHasOwner
	CreateInvitations       *invitations.CreateInvitations
	ListInvitations         *invitations.ListInvitations
	ResendInvitation        *invitations.ResendInvitation
	RevokeInvitation        *invitations.RevokeInvitation
	PreviewInvitation       *invitations.PreviewInvitation
	AcceptInvitation        *invitations.AcceptInvitation

	CompleteTwoFactorChallenge *auth.CompleteTwoFactorChallenge
	IdentitySecrets            *identity.Secrets
	NotificationCenter         *notifications.Center
	NotificationPresence       *notifications.Presence
	NotificationDestinations   *notifications.ManageDestinations
	NotificationUnsubscribes   *notifications.Unsubscribes
	PushDevices                *notifications.Devices
	Phones                     *notifications.Phones
	IdentityVerifier           *identity.Verifier
	IdentityKeySets            *identity.KeySets
	IdentitySetup              *identity.Setup
	IdentityChecker            *identity.Checker
	IdentityStats              *identity.Stats
	HelpCenters                *helpcenters.HelpCenters
	Collections                *helpcenters.Collections
	Articles                   *helpcenters.Articles
	Translations               *helpcenters.Translations
	KnowledgeSettings          *knowledge.Settings
	KnowledgeSources           *knowledgesources.Engine
	Webhooks                   *webhooks.Webhooks
	HelpImages                 *helpcenters.Images
	HelpCenterAddresses        helpcenters.Addresses
	HelpPublic                 *helpcenters.Public
	HelpThemes                 *helpcenters.Themes
	HelpReaders                *helpcenters.Readers
	HelpRatings                *helpcenters.Ratings
	HelpDomains                *helpcenters.Domains
	HelpSubfolders             *helpcenters.Subfolders
	HelpDomainHosts            *helpcenters.DomainHosts
	HelpAnalytics              *helpcenters.Analytics
	ConversationRatings        *ratings.Ratings
	IdentityPasses             *identity.Passes
	ChangelogEntries           *changelog.Entries
	ChangelogSubscribers       *changelog.Subscribers
	ChangelogPublic            *changelog.Public
	Feedback                   *feedback.Posts
	Tickets                    *tickets.Tickets
	TicketReports              *ticketreports.Reports
	TicketIssues               *issues.Issues
	TicketImports              *ticketimports.Importer
	Migrations                 *migrations.Migrations
	SLA                        *sla.SLA
	Workflows                  *workflows.Workflows
	Schedules                  *schedules.Schedules
	Procedures                 *procedures.Procedures
	Audiences                  *audiences.Audiences
	Broadcasts                 *broadcasts.Broadcasts
	Series                     *series.Series
	Attributes                 *attributes.Definitions
	AIAttributes               *aiattributes.Attributes
	Events                     *events.Events
	ContactLists               *contactlists.Lists
	WorkflowEngine             *engine.Engine
	WorkflowSims               *workflowsims.Simulations
	ShowAccessPolicy           *accesspolicy.ShowAccessPolicy
	UpdateAccessPolicy         *accesspolicy.UpdateAccessPolicy
	ClearAccessPolicy          *accesspolicy.ClearAccessPolicy
	ListRoles                  *roles.ListRoles
	ShowRole                   *roles.ShowRole
	CreateRole                 *roles.CreateRole
	UpdateRole                 *roles.UpdateRole
	DeleteRole                 *roles.DeleteRole
	AssignRole                 *roles.AssignRole
	RoleNames                  *roles.RoleNames
	ListPermissions            *roles.ListPermissions
	CreateSSOConnection        *sso.CreateConnection
	UpdateSSOConnection        *sso.UpdateConnection
	ListSSOConnections         *sso.ListConnections
	ShowSSOConnection          *sso.ShowConnection
	DeleteSSOConnection        *sso.DeleteConnection
	OrganizationDomains        *sso.Domains
	SSOOperator                *sso.Operator
	StartSSOSignIn             *ssologin.StartSignIn
	ConsumeSAML                *ssologin.ConsumeSAML
	ConsumeOIDC                *ssologin.ConsumeOIDC
	CompleteSSOLogin           *ssologin.CompleteSSOLogin
	SSOMetadata                *ssologin.Metadata
	StartSSOTest               *ssologin.StartTest
	LookupSSO                  *ssologin.Lookup
	ListAuthFactors            *factors.ListAuthFactors
	AddAuthFactor              *factors.AddAuthFactor
	ActivateAuthFactor         *factors.ActivateAuthFactor
	UpdateAuthFactor           *factors.UpdateAuthFactor
	RemoveAuthFactor           *factors.RemoveAuthFactor
	RemoveAllAuthFactors       *factors.RemoveAllAuthFactors
	RegenerateRecoveryCodes    *factors.RegenerateRecoveryCodes
	DisableTwoFactor           *factors.DisableTwoFactor

	ListTeams        *teams.ListTeams
	ShowTeam         *teams.ShowTeam
	ListMemberTeams  *teams.ListMemberTeams
	CreateTeam       *teams.CreateTeam
	UpdateTeam       *teams.UpdateTeam
	DeleteTeam       *teams.DeleteTeam
	PurgeTeam        *teams.PurgeTeam
	AddTeamMembers   *teams.AddTeamMembers
	RemoveTeamMember *teams.RemoveTeamMember
	ImportMembers    *memberimports.ImportMembers

	RecordAuditLog     *audit.RecordAuditLog
	ListAuditLogs      *audit.ListAuditLogs
	ShowAuditLog       *audit.ShowAuditLog
	ExportAuditLogs    *audit.ExportAuditLogs
	ExportMembers      *members.ExportMembers
	ListSecurityEvents *auth.ListSecurityEvents

	CreatePersonalAccessToken *tokens.CreatePersonalAccessToken
	ListPersonalAccessTokens  *tokens.ListPersonalAccessTokens
	ShowPersonalAccessToken   *tokens.ShowPersonalAccessToken
	RenamePersonalAccessToken *tokens.RenamePersonalAccessToken
	RevokePersonalAccessToken *tokens.RevokePersonalAccessToken
	ListTokenAbilities        *tokens.ListTokenAbilities

	Inbox         *InboxActions
	AI            *AIActions
	OperatorAgent *OperatorAgentActions
	Products      *ProductActions
	Videos        *VideoActions
	Integrations  *IntegrationActions

	Assignment       *assignment.Assigner
	AssignmentStatus *assignment.ShowAssignmentStatus

	RecordTyping *conversations.RecordTyping

	CreateEmailAddress   *email.CreateEmailAddress
	ListEmailAddresses   *email.ListEmailAddresses
	ListSuppressions     *email.ListContactSuppressions
	LiftSuppression      *email.LiftSuppression
	ShowEmailAddress     *email.ShowEmailAddress
	RecommendGuide       *email.RecommendGuide
	UpdateEmailAddress   *email.UpdateEmailAddress
	DeleteEmailAddress   *email.DeleteEmailAddress
	SendEmailAddressTest *email.SendEmailAddressTest
	ShowEmailAddressTest *email.ShowEmailAddressTest
	ListInboundEmails    *email.ListInboundEmails
	ReceiveInboundEmail  *email.ReceiveInboundEmail
	InboundHealth        *email.InboundHealth
	InboundDoctor        *email.InboundDoctor
	BackfillInbound      *email.BackfillInbound
	InboundBudget        *mailbox.Budget
	InboundMetrics       *email.InboundMetrics
	ProcessInboundEmail  *email.ProcessInboundEmail
	RecordDeliveryEvent  *email.RecordDeliveryEvent
	SendEmailMessage     *email.SendEmailMessage

	Reports           *reports.Reports
	ReportMaintenance *reports.Maintenance
	ReportDigests     *reports.Digests
}

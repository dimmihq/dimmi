/*
 * Setting up what no page can create yet, straight in the end-to-end
 * server's own database, the way an operator would: a teammate joining
 * a workspace before invitations exist. Values travel as psql variables,
 * never pasted into the statement, which psql reads from its input.
 */
import { execFileSync } from "node:child_process";

const database = process.env.E2E_DATABASE ?? "dimmi_e2e";

function psql(sql: string, variables: Record<string, string>): string {
  const args = ["compose", "exec", "-T", "postgres", "psql", "-U", "postgres", "-d", database, "-v", "ON_ERROR_STOP=1"];
  for (const [name, value] of Object.entries(variables)) {
    args.push("-v", `${name}=${value}`);
  }

  return execFileSync("docker", [...args, "-q", "-t", "-A"], {
    input: sql,
    stdio: ["pipe", "pipe", "pipe"],
  }).toString();
}

const crockford = "0123456789abcdefghjkmnpqrstvwxyz";

/*
 * publicId turns a row's UUID into the public id clients see: the
 * prefix and the UUID as 26 Crockford base32 characters.
 */
export function publicId(prefix: string, uuid: string): string {
  let value = BigInt(`0x${uuid.replaceAll("-", "")}`);
  const chars: string[] = [];
  for (let i = 0; i < 26; i++) {
    chars.unshift(crockford[Number(value & 31n)] ?? "0");
    value >>= 5n;
  }
  return `${prefix}_${chars.join("")}`;
}

/*
 * startConversation starts a conversation on a messenger widget in the
 * workspace the owner with ownerEmail created, as a customer writing in
 * would, and returns its public id.
 */
export function startConversation(ownerEmail: string): string {
  const id = psql(
    `WITH ws AS (
       SELECT m.workspace_id FROM workspace_members m JOIN users u ON u.id = m.user_id
       WHERE u.email = :'owner' AND m.role = 'owner'
     ), inbox AS (
       INSERT INTO inboxes (workspace_id, name) SELECT workspace_id, 'Realtime' FROM ws RETURNING id, workspace_id
     ), channel AS (
       INSERT INTO channel_connections (workspace_id, inbox_id, type, name, status, config)
       SELECT workspace_id, id, 'widget', 'Website', 'active', '{}' FROM inbox RETURNING id, workspace_id, inbox_id
     ), contact AS (
       INSERT INTO contacts (workspace_id, kind, name) SELECT workspace_id, 'user', 'Bob Lee' FROM ws RETURNING id
     ), number AS (
       UPDATE workspaces SET next_conversation_number = next_conversation_number + 1
       WHERE id = (SELECT workspace_id FROM ws) RETURNING next_conversation_number - 1 AS n
     )
     INSERT INTO conversations (workspace_id, number, inbox_id, channel_connection_id, contact_id, subject, status, source)
     SELECT channel.workspace_id, number.n, channel.inbox_id, channel.id, contact.id, 'Card declined', 'open', '{}'
     FROM channel, contact, number RETURNING id`,
    { owner: ownerEmail },
  );

  return publicId("conv", id.trim().split("\n")[0] ?? "");
}

/*
 * addTeammate makes the person with the email a verified member, with
 * the role, of the workspace the owner with ownerEmail created.
 */
export function addTeammate(ownerEmail: string, email: string, role: "admin" | "member") {
  psql(
    `UPDATE users SET email_verified_at = now() WHERE email = :'email';
     INSERT INTO workspace_members (workspace_id, user_id, role, joined_via)
     SELECT m.workspace_id, u.id, :'role', 'invitation'
     FROM workspace_members m JOIN users o ON o.id = m.user_id, users u
     WHERE o.email = :'owner' AND m.role = 'owner' AND u.email = :'email'`,
    { owner: ownerEmail, email, role },
  );
}

/*
 * finishSetup marks every workspace the person owns as set up, as walking
 * its onboarding steps would, so the app opens straight away.
 */
export function finishSetup(ownerEmail: string) {
  psql(
    `UPDATE workspaces SET onboarding_step = 'done', onboarding_completed_at = now()
     WHERE id IN (SELECT m.workspace_id FROM workspace_members m JOIN users u ON u.id = m.user_id
                  WHERE u.email = :'owner' AND m.role = 'owner')`,
    { owner: ownerEmail },
  );
}

/*
 * verifyEmail marks the person's address as proven, as following the
 * mailed link would.
 */
export function verifyEmail(email: string) {
  psql("UPDATE users SET email_verified_at = now() WHERE email = :'email'", { email });
}

/*
 * ageSessions moves every session of the person with the email back by
 * the minutes, as if they signed in and last worked that long ago.
 */
export function ageSessions(email: string, minutes: number) {
  psql(
    `UPDATE sessions SET authenticated_at = authenticated_at - make_interval(mins => :'minutes'::int),
       data = data - 'worked_at'
     WHERE user_id = (SELECT id FROM users WHERE email = :'email')`,
    { email, minutes: String(minutes) },
  );
}

/*
 * markTwoFactorOn marks the person's account as protected by a second
 * factor, as a person who then lost their phone would have it.
 */
export function markTwoFactorOn(email: string) {
  psql("UPDATE users SET two_factor_confirmed_at = now() WHERE email = :'email'", { email });
}

/*
 * handToTeam gives every conversation of the workspace the owner with
 * ownerEmail created to the team with the name, as an assignment would.
 */
export function handToTeam(ownerEmail: string, team: string) {
  psql(
    `UPDATE conversations c SET assignee_team_id = t.id
     FROM teams t, workspace_members m JOIN users o ON o.id = m.user_id
     WHERE o.email = :'owner' AND m.role = 'owner'
       AND t.workspace_id = m.workspace_id AND t.name = :'team' AND c.workspace_id = m.workspace_id`,
    { owner: ownerEmail, team },
  );
}

/*
 * conversationTeams lists the team holding each conversation of the
 * workspace the owner with ownerEmail created, an empty string for a
 * conversation no team holds.
 */
export function conversationTeams(ownerEmail: string): string[] {
  return psql(
    `SELECT coalesce(t.name, '') FROM conversations c
     JOIN workspace_members m ON m.workspace_id = c.workspace_id JOIN users o ON o.id = m.user_id
     LEFT JOIN teams t ON t.id = c.assignee_team_id
     WHERE o.email = :'owner' AND m.role = 'owner' ORDER BY c.number`,
    { owner: ownerEmail },
  )
    .split("\n")
    .slice(0, -1);
}

/*
 * stopMail stops all mail to the address in the workspace the owner with
 * ownerEmail created, as a hard bounce would.
 */
export function stopMail(ownerEmail: string, email: string) {
  psql(
    `INSERT INTO email_suppressions (workspace_id, email, reason, scope, source, details, created_at, updated_at)
     SELECT m.workspace_id, :'email', 'hard_bounce', 'all', 'dsn', '{}', now(), now()
     FROM workspace_members m JOIN users u ON u.id = m.user_id
     WHERE u.email = :'owner' AND m.role = 'owner'`,
    { owner: ownerEmail, email },
  );
}

/*
 * resumeMail lets mail reach the address again.
 */
export function resumeMail(email: string) {
  psql("DELETE FROM email_suppressions WHERE email = :'email'", { email });
}

/*
 * keepScreenshot makes a picture of the workspace the owner with
 * ownerEmail created a screenshot Operator took of a connected product,
 * with one frame drawn on it and one thing in it to click at 700, 300. The picture stands in for its own clean
 * original, and is width by height at one pixel to a point.
 */
export function keepScreenshot(ownerEmail: string, path: string, width: number, height: number) {
  psql(
    `WITH ws AS (
       SELECT m.id AS member_id, m.workspace_id FROM workspace_members m JOIN users u ON u.id = m.user_id
       WHERE u.email = :'owner' AND m.role = 'owner'
     ), product AS (
       SELECT p.id FROM product_connections p JOIN ws ON ws.workspace_id = p.workspace_id LIMIT 1
     )
     INSERT INTO article_captures (workspace_id, connection_id, created_by_member_id, status, description,
       original_path, paths, width, height, marks, elements, taken_at)
     SELECT workspace_id, (SELECT id FROM product), member_id, 'ready', 'The inbox', ltrim(:'path', '/'),
       ARRAY[:'path'], :'width'::real, :'height'::real,
       '[{"kind":"box","x":300,"y":200,"width":160,"height":40}]',
       '[{"x":700,"y":300,"width":120,"height":40}]', now() FROM ws`,
    { owner: ownerEmail, path, width: String(width), height: String(height) },
  );
}

/*
 * factCheck records that Operator checked the owner's article with that
 * title and found one passage wrong: the check itself, and the fix it
 * suggests with the line that proves it.
 */
export function factCheck(ownerEmail: string, title: string, fix: { find: string; replace: string; quote: string }) {
  psql(
    `WITH ws AS (
       SELECT m.id AS member_id, m.workspace_id FROM workspace_members m JOIN users u ON u.id = m.user_id
       WHERE u.email = :'owner' AND m.role = 'owner'
     ), checked AS (
       UPDATE articles a SET fact_checked_at = now(), fact_check_result = 'wrong', fact_checked_hash = content_hash
       FROM ws WHERE a.workspace_id = ws.workspace_id AND a.title = :'title'
       RETURNING a.id, a.workspace_id, a.title, a.body_markdown, ws.member_id
     )
     INSERT INTO operator_changesets (workspace_id, member_id, title, reason, operations)
     SELECT workspace_id, member_id, 'Correct the export window',
       'This page says exports expire after 14 days. The product keeps them for 7 days.',
       jsonb_build_array(jsonb_build_object('kind', 'article.edit_draft', 'article_id', id,
         'label', 'Edit the draft of “' || title || '”', 'body', replace(body_markdown, :'find', :'replace'),
         'proof', jsonb_build_array(jsonb_build_object('quote', :'quote', 'source', 'src/export.ts in acme/app'))))
     FROM checked`,
    { owner: ownerEmail, title, ...fix },
  );
}

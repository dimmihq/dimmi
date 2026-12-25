/*
 * A folder of the team's own site the help center answers in, such as
 * acme.com/help. The team types the address, then adds one forwarding
 * rule to its site, shown ready to paste for the usual hosts. We open
 * the folder through the site in the background, and links switch to it
 * once the help center answers there. The other addresses keep working.
 */
import { RiFolderLine } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Chip } from "@/components/base/badges/chip";
import { Notification } from "@/components/base/notification/notification";
import {
  checkHelpCenterSubfolder,
  type DomainStatus,
  type HelpCenterSubfolder as Folder,
  helpCenterSubfolderQuery,
  removeHelpCenterSubfolder,
  setHelpCenterSubfolder,
} from "@/lib/api/help-center-sites";
import { type HelpCenter, helpCentersQuery } from "@/lib/api/help-centers";

import { Action, Choice, Danger, Field } from "./controls";
import { forwardingRule, type SiteHost, siteHosts } from "./forwarding-rules";
import { Glyph, Item, Row, Section } from "./layout";
import { Snippet } from "./snippet";

const statuses: Record<DomainStatus, { label: string; color: "lime" | "orange" | "rose" }> = {
  pending: { label: "Checking", color: "orange" },
  verified: { label: "Live", color: "lime" },
  failed: { label: "Failed", color: "rose" },
};

export function HelpCenterSubfolder({ workspace, center }: { workspace: string; center: HelpCenter }) {
  const queryClient = useQueryClient();
  const query = helpCenterSubfolderQuery(workspace, center.id);
  const { data: folder, isPending } = useQuery(query);
  const [address, setAddress] = useState("");
  const settle = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: query.queryKey }),
      queryClient.invalidateQueries({ queryKey: helpCentersQuery(workspace).queryKey }),
    ]);
  const add = useMutation({
    mutationFn: () => setHelpCenterSubfolder(workspace, center.id, address.trim()),
    onSuccess: settle,
  });
  const check = useMutation({ mutationFn: () => checkHelpCenterSubfolder(workspace, center.id), onSuccess: settle });
  const remove = useMutation({ mutationFn: () => removeHelpCenterSubfolder(workspace, center.id), onSuccess: settle });
  const error = add.error ?? check.error ?? remove.error;

  return (
    <Section
      title="Folder on your site"
      description="Serve this help center inside your own website, such as yourcompany.com/help."
      loading={isPending}
      rows={1}
    >
      {error ? (
        <div className="py-2.5 pe-2.5">
          <Notification status="error" title={error.message} dismissible={false} role="alert" />
        </div>
      ) : null}
      {folder ? (
        <>
          <Item
            mark={<Glyph icon={RiFolderLine} />}
            title={folder.url}
            detail={
              folder.status === "verified" ? "Readers reach this help center here." : "Add the rule below to your site."
            }
          >
            <Chip variant="caption" color={statuses[folder.status].color}>
              {statuses[folder.status].label}
            </Chip>
            {folder.status === "verified" ? null : (
              <Action loading={check.isPending} onPress={() => check.mutate()}>
                Check now
              </Action>
            )}
          </Item>
          {folder.failure_reason ? (
            <div className="py-2.5 pe-2.5">
              <Notification status="information" title={folder.failure_reason} dismissible={false} />
            </div>
          ) : null}
          <Forwarding folder={folder} />
          <Row label="Remove folder" description="Links use the help center's other address again.">
            <Danger onPress={() => remove.mutate()}>Remove</Danger>
          </Row>
        </>
      ) : (
        <Row label="Address" description="A folder on your site. You then add one forwarding rule we show you.">
          <div className="flex items-center gap-2">
            <Field label="Address" value={address} placeholder="yourcompany.com/help" onChange={setAddress} />
            <Action loading={add.isPending} onPress={() => add.mutate()}>
              Add folder
            </Action>
          </div>
        </Row>
      )}
    </Section>
  );
}

/*
 * Forwarding is the rule to add to the team's site, for the host it
 * picks.
 */
function Forwarding({ folder }: { folder: Folder }) {
  const [host, setHost] = useState<SiteHost>("Vercel");
  const rule = forwardingRule(host, folder);

  return (
    <>
      <Row label="Forwarding rule" description="Sends this folder of your site to your help center.">
        <Choice
          label="Where your site is hosted"
          options={siteHosts}
          value={host}
          onChange={(picked) => setHost(siteHosts.find((h) => h === picked) ?? "Vercel")}
        />
      </Row>
      <div className="py-2.5 pe-3">
        <Snippet code={rule.code} hint={rule.hint} className="bg-background-primary-default" />
      </div>
    </>
  );
}

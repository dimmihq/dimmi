import { type Priority, priorities } from "@/lib/api/inbox";
import type { Member } from "@/lib/api/workspace";
import type { Choice } from "@/lib/picker";
import { priorityWords } from "@/lib/words";
import { Avatar, NoAvatar } from "@/ui/avatar";

/*
 * assigneeChoices lists the team, with nobody first under an empty key.
 */
export function assigneeChoices(members: Member[] | undefined, current: string | null): Choice[] {
  return [
    { key: "", label: "Nobody", mark: <NoAvatar size={28} />, selected: current === null },
    ...(members ?? []).map((member) => ({
      key: member.id,
      label: member.user.name,
      mark: <Avatar name={member.user.name} url={member.user.avatar_url} size={28} />,
      selected: member.id === current,
    })),
  ];
}

export function priorityChoices(current: Priority): Choice[] {
  return priorities.map((priority) => ({
    key: priority,
    label: priorityWords[priority],
    selected: priority === current,
  }));
}

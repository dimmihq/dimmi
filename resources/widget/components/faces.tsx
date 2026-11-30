/*
 * The team's faces in an overlapping row: each teammate's avatar, or
 * their initials when they have none.
 */
import type { Member } from "../content";
import { initials } from "../text";

export function Faces({ team, className = "" }: { team: Member[]; className?: string }) {
  return (
    <span className={`faces ${className}`.trim()}>
      {team.map((member) => (
        <span key={member.name}>{member.avatar ? <img src={member.avatar} alt="" /> : initials(member.name)}</span>
      ))}
    </span>
  );
}

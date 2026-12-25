/*
 * A presenter's picture. It is a private file, so it is loaded with the
 * teammate's session.
 */
import { useQuery } from "@tanstack/react-query";

import { Skeleton } from "@/components/base/skeleton/skeleton";
import { presenterPictureQuery } from "@/lib/api/videos";
import { cx } from "@/utils/cx";

export function PresenterPicture({
  workspace,
  presenter,
  picture,
  alt = "",
  className,
}: {
  workspace: string;
  presenter: string;
  picture: number;
  alt?: string;
  className?: string;
}) {
  const { data: address } = useQuery(presenterPictureQuery(workspace, presenter, picture));

  if (!address) {
    return <Skeleton className={cx("size-full", className)} />;
  }

  return <img src={address} alt={alt} className={cx("size-full object-cover", className)} />;
}

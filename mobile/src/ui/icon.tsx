import Svg, { Path } from "react-native-svg";

import { type IconName, iconPaths } from "./icon-paths";
import { type Colors, useColors } from "./theme";

export type { IconName };

/*
 * Icon draws one of dimmi's icons. The label beside it, or on the button
 * around it, says what it means, so it is hidden from screen readers.
 */
export function Icon({
  name,
  size = 22,
  color = "icon",
}: {
  name: IconName;
  size?: number;
  color?: keyof Colors | (string & {});
}) {
  const colors = useColors();

  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" aria-hidden>
      <Path d={iconPaths[name]} fill={color in colors ? colors[color as keyof Colors] : color} />
    </Svg>
  );
}

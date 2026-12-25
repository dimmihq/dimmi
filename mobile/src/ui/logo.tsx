import Svg, { G, Path } from "react-native-svg";

import { useColors } from "./theme";

const bands = [
  "M4,24 A20,20 0 0 1 17.714,5.014 L42.986,30.286 A20,20 0 0 1 24,44 L11,44 A7,7 0 0 1 4,37 Z",
  "M19.756,4.456 A20,20 0 0 1 24.713,4.013 L43.987,23.287 A20,20 0 0 1 43.544,28.244 Z",
  "M27.633,4.333 A20,20 0 0 1 34.99,7.29 L40.71,13.01 A20,20 0 0 1 43.667,20.367 Z",
];

export function Logo({ size = 44 }: { size?: number }) {
  const { text } = useColors();

  return (
    <Svg width={size} height={size} viewBox="0 0 40 40" accessibilityLabel="dimmi">
      <G transform="translate(-4,-4)">
        {bands.map((d) => (
          <Path key={d} d={d} fill={text} />
        ))}
      </G>
    </Svg>
  );
}

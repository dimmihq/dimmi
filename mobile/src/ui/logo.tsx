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

const googleParts = [
  [
    "#4285F4",
    "M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.27-4.74 3.27-8.1z",
  ],
  [
    "#34A853",
    "M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84A11 11 0 0 0 12 23z",
  ],
  ["#FBBC05", "M5.84 14.09a6.6 6.6 0 0 1 0-4.18V7.07H2.18a11 11 0 0 0 0 9.86z"],
  [
    "#EA4335",
    "M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84C6.71 7.31 9.14 5.38 12 5.38z",
  ],
] as const;

export function GoogleMark({ size = 20 }: { size?: number }) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" aria-hidden>
      {googleParts.map(([fill, d]) => (
        <Path key={fill} d={d} fill={fill} />
      ))}
    </Svg>
  );
}

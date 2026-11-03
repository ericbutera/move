"use client";

import { ResponsiveContainer } from "recharts";
import type { ComponentProps } from "react";

export default function ResponsiveChart(
  props: ComponentProps<typeof ResponsiveContainer>,
) {
  return (
    <ResponsiveContainer
      width="100%"
      height="100%"
      minWidth={320}
      minHeight={208}
      initialDimension={{ width: 320, height: 208 }}
      {...props}
    />
  );
}

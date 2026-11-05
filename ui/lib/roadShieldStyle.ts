import type { FilterSpecification, StyleSpecification } from "maplibre-gl";
// OpenMapTiles roads without a reference have no ref_length. Exclude them from
// numeric shield-length filters instead of asking MapLibre to compare null.
function referenceLength(expression: unknown): unknown {
  if (!Array.isArray(expression)) return expression;
  if (expression[0] === "get" && expression[1] === "ref_length")
    return ["coalesce", expression, Number.MAX_SAFE_INTEGER];
  return expression.map(referenceLength);
}
export function roadShieldStyle(style: StyleSpecification): StyleSpecification {
  return {
    ...style,
    layers: style.layers.map((layer) => {
      if (
        layer.type !== "symbol" ||
        layer["source-layer"] !== "transportation_name" ||
        !layer.filter
      )
        return layer;
      return {
        ...layer,
        filter: referenceLength(layer.filter) as FilterSpecification,
      };
    }),
  };
}

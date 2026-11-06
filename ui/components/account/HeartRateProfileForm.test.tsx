import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HeartRateProfileForm from "./HeartRateProfileForm";
import HeartRateProfileHistory from "./HeartRateProfileHistory";
import { heartRateProfileBody } from "@/lib/useHeartRateProfiles";

const profile = {
  effective_date: "2020-01-01",
  ceilings_bpm: [120, 140, 160, 180],
};

test("dated settings keep explicit thresholds and support disabling without guessed defaults", () => {
  const data = new FormData();
  data.set("effective_date", profile.effective_date);
  profile.ceilings_bpm.forEach((value, index) =>
    data.set(`ceiling_${index + 1}`, String(value)),
  );
  expect(heartRateProfileBody(data, false)).toEqual(profile);
  expect(heartRateProfileBody(data, true)).toEqual({
    ...profile,
    ceilings_bpm: [],
  });
  const html = renderToStaticMarkup(
    <HeartRateProfileForm profile={profile} saving onSave={vi.fn()} />,
  );
  for (const text of [
    "2020-01-01",
    'value="120"',
    "disabled",
    "Disable zones from this date",
  ])
    expect(html).toContain(text);
});

test("history shows explicit disabled dates", () => {
  const html = renderToStaticMarkup(
    <HeartRateProfileHistory
      profiles={[{ ...profile, ceilings_bpm: [] }]}
      onSelect={vi.fn()}
    />,
  );
  expect(html).toContain("Disabled");
  expect(html).toContain("January 1, 2020");
});

test("saved dated settings keep their date and thresholds available for editing", () => {
  const html = renderToStaticMarkup(
    <HeartRateProfileForm profile={profile} saving={false} onSave={vi.fn()} />,
  );
  expect(html).toContain('value="2020-01-01"');
  expect(html).toContain('value="180"');
});

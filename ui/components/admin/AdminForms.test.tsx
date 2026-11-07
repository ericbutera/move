import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import AdminUserEditFields from "./AdminUserEditFields";
import AdminUserMenu from "./AdminUserMenu";
import type { AdminUser } from "@/lib/adminTypes";

const user: AdminUser = {
  id: "00000000-0000-4000-8000-000000000001",
  user_id: 7,
  name: "Rider",
  email: "rider@example.test",
  is_admin: false,
  disabled: false,
  created_at: "2026-01-05T19:05:00Z",
  updated_at: "2026-01-05T19:05:00Z",
};
const editor = {
  isAdmin: false,
  disabled: false,
  pending: false,
  canSave: false,
  setAdmin: () => undefined,
  setDisabled: () => undefined,
  save: async () => undefined,
  error: undefined,
};

test("user editing reuses activity form controls with provider-owned identity and explicit account access", () => {
  const html = renderToStaticMarkup(
    <AdminUserEditFields name={user.name} email={user.email} editor={editor} />,
  );
  for (const label of [
    "Name",
    "Email",
    "Administrator",
    "Account disabled",
    'class="fieldset w-full"',
    'class="input w-full"',
  ])
    expect(html).toContain(label);
  expect(html).toContain("managed by the sign-in provider");
  expect(html.match(/disabled=""/g)).toHaveLength(2);
});

test("user action menu links to exact owner filters", () => {
  const html = renderToStaticMarkup(
    <AdminUserMenu user={user} onSelect={() => undefined} />,
  );
  expect(html).toContain("/admin/activities?user_id=" + user.id);
  expect(html).toContain("/admin/integrations?user_id=" + user.id);
  expect(html).toContain("Edit user");
  expect(html).toContain(`/admin/users/${user.id}/reprocess`);
  expect(html).toContain("View details");
  expect(html).toContain('data-icon="gear"');
});

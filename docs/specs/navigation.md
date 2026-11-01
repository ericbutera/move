# Navigation

- Reuse Bike's responsive DaisyUI menu: Home, Activities, disabled Maps, Training groups and an Account popover.
- Home is public; Activities, Account and uploads require sign-in. Signed-out visitors follow the login flow before opening those destinations.
- Home, Activities and Account are enabled page destinations. Activities opens `/activities` and its upload shortcut opens `/upload`; unavailable destinations remain disabled buttons.
- Account opens `/account`; sign-in/sign-up returns there through the existing OIDC gateway. Theme and sign-out remain in the Account menu.
- Selecting Account closes the open navigation popovers. Native browser popovers own menu focus, dismissal and keyboard behavior.
- Account shows the saved profile and Strava connection described in [account](account.md). Home offers a direct account shortcut.
- Verify available destinations with one focused navigation unit test and the existing UI checks.

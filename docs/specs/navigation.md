# Navigation

- Reuse Bike's responsive DaisyUI menu: Home, disabled activity/map destinations, Training groups and an Account popover.
- Home and Account are the only enabled page destinations. Keep unavailable pages visible as disabled buttons; opening a menu does not enable its pages.
- Account opens `/account`; sign-in/sign-up returns there through the existing OIDC gateway. Theme and sign-out remain in the Account menu.
- Selecting Account closes the open navigation popovers. Native browser popovers own menu focus, dismissal and keyboard behavior.
- Account shows the saved profile and Strava connection described in [account](account.md). Home offers a direct account shortcut.
- Verify available destinations with one focused navigation unit test and the existing UI checks.

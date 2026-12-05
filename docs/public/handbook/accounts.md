# Users & sessions

Open **Administration → Users & sessions** to find a person, check their browser sessions or change how they sign in. A login is separate from an employee record in Directory. For integrations that authenticate with a key, use [Service accounts](service-accounts.md).

## Find an account

The **Total accounts**, **Enabled** and **Disabled** cards count human accounts across the directory. Filtering the table leaves these totals unchanged.

1. Select the funnel above the table to show the column filters.
2. Enter part of the account name or email address, choose a status, set a date range or enter an exact active-session count. You can combine filters and sort by a column heading.
3. Open **Details** on the matching row. Clear the filters if an account you expect to see is missing.

**Refresh** updates the table and totals immediately and repeats every five seconds. Select it again to stop. Automatic refresh pauses while an account dialog is open or the browser tab is hidden.

To change the cards, open **Page settings → Widgets** in the three-dot menu. Drag a card or use the arrow keys on its handle to move it. Use the eye icon to hide or show a card, then select **Done**. The layout is saved for your account and this page in the current browser.

## Read the session list

The account details show status, email address, sign-in providers, creation time and last authentication. **Last authentication** is the latest recorded sign-in across the account’s identities. **Last active** belongs to an individual browser session.

| Session column | Meaning |
|---|---|
| Browser | Browser label recorded for the session. Several sessions can have the same label. |
| Signed in | Time the user authenticated for this session. |
| Last active | Most recent activity recorded for this browser session. |
| Expires | Earlier of the browser session’s expiry and the authentication’s expiry. |

The count covers valid, indexed browser sessions. The list shows the 100 most recently active. After an upgrade, an older session may appear only when the browser next connects. Expired and revoked sessions have no history view here.

## Add a local user

1. Select **Add user** and enter a unique **Login name**.
2. Enter a password of at least 15 characters in **New password** and **Repeat password**, then select **Save**.
3. Find the new row. Use the pencil to add a display name and contact email.
4. Arrange role assignment through the host application before the user needs access.

**A newly created user has no roles.** The plugin currently has no control to assign or remove a human user’s roles. The host can use Gomnium’s RBAC store methods `AssignRole` and `RevokeRole`. Even a successful sign-in can leave the user without access to the session endpoint or application pages. See [Roles and permissions](roles.md).

The profile editor changes the display name and email address. The login name stays the same. If an external identity provider manages the profile, make changes there. Password reset is available only when the account has a local credential.

## Choose the right action

Open **Details** and check the account before acting.

| Goal | Action | Effect |
|---|---|---|
| End existing sessions | **Sign out everywhere** and confirm | All existing sessions stop working. An enabled account can sign in again with the same credentials. |
| Replace a local password | **Reset password**, enter the new password twice and save | Replaces the local credential and ends existing sessions on every device. |
| Stop someone signing in | **Disable account** and confirm | Ends existing access and blocks new sign-ins. You cannot disable your own account. |
| Restore access | **Enable account** and confirm | Allows a fresh sign-in. Old sessions remain invalid. |

Individual sessions cannot be revoked from this screen. To suspend access, disable the account. The directory has no delete action for human users.

## Set the inactivity policy

This installation-wide policy automatically disables dormant human accounts. A user can have zero active sessions and still be well within the inactivity period.

1. Open **Page settings → Inactivity policy**.
2. Leave **Configuration default** selected to use the host’s `administration.inactivity_days` setting. Skeleton ships with **90 days**.
3. To override the default, clear the checkbox and enter **Days without activity**. Use **1–3650** days, or **0** to turn off automatic deactivation.
4. Select **Save** and check the effective value above the table. Select **Configuration default** and save again to remove the override.

The two modes protect different accounts in the PostgreSQL implementation.

| Mode | Exemption from automatic deactivation |
|---|---|
| Configuration default | Users with `accounts:inactivity`, including through a parent role. |
| Positive override | The administrator who last saved the override. Saving it as another administrator transfers the exemption. |

The timer starts from the latest of account creation, successful authentication, re-enablement or a verified token renewal recorded by the host. Browsing an open session alone does not reset it.

With the scheduler enabled, Skeleton runs **Inactive accounts** hourly for up to 200 accounts per run. It also runs **Expired sessions** hourly. Both jobs continue when the Administration plugin is disabled. A positive override requires the scheduler to be enabled. If accounts remain enabled past the threshold, check that the scheduler is running and the job is succeeding. To restore a disabled account, use **Enable account**.

## Permissions

The browser needs the page grant, the relevant backend route grants and `accounts:read`. Each additional action has its own permission.

| Action | Additional permission |
|---|---|
| Add a local user | `accounts:create` |
| Edit a local profile | `accounts:edit-profile` |
| Reset a local password | `accounts:reset-password` |
| Sign out everywhere | `accounts:revoke-sessions` |
| Disable or enable an account | `accounts:status` |
| View or change the inactivity policy | `accounts:inactivity` |

If a change cannot be confirmed, refresh the account and check its current state before retrying.

[Handbook](index.md) · [Roles and permissions](roles.md) · [Service accounts](service-accounts.md) · [HTTP routes](http-routes.md)

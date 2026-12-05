# Use the Skeleton workspace

Sign in to see the pages your account can open. To try the grid controls, start with **Directory → Employees**. The [directory guide](directory.md) explains which records and fields each demo role can change.

## Sign in and sign out

1. Open the address for your installation. Skeleton checks for an existing browser session before showing the sign-in form.
2. Enter the exact **Username or email** registered for your account and your **Password**. The login is case-sensitive. A contact email only works if it is also your registered login.
3. Select **Sign in**. If sign-in fails, recheck the login and enter the password again. The form clears the password after each attempt.

On a demo installation, the sign-in page may show credentials for trying different roles. Use the credentials provided by that installation. The seeded logins are normally `employee`, `manager` and `administrator`. There is no universal demo password or self-registration form.

**Save your work on every device before signing out.** Open the account menu in the upper right and choose **Sign out**. A successful sign-out in Skeleton revokes all browser sessions for your account. Other tabs and devices return to sign-in when they next make a protected request. If sign-out reports an error, use **Retry**. An already expired session cannot authorize sign-out on other devices.

Skeleton uses a browser cookie for the session. Its defaults are 30 minutes without session activity and a maximum lifetime of 8 hours. Closing a tab is no guarantee that the session has ended. Use **Sign out** on a shared device.

## Open a page

Choose an icon in the vertical rail on the left, then choose a page in its drawer. The arrow beside the drawer title collapses the menu to icons or initials. Hover to see a label, or expand the drawer to see the full list. On a small screen, use the menu button in the top bar.

A group can expand to show nested pages and can also open a page of its own. A numbered badge can indicate an item that needs attention. The top bar shows the current page title.

You can bookmark a page or use browser history to return to it. A bookmark gives the next user no additional access. If the requested page is unavailable, Skeleton may open the first available page. Check the title before you edit.

## Choose your language, date format and appearance

| Control | What it changes | Where it is remembered |
| --- | --- | --- |
| Globe icon | Changes the language immediately. Choose from the published languages, initially English and German. | This browser, including the sign-in screen. |
| **Account → Profile → Preferred language** | Applies your chosen language when you sign in or restore a session. **Browser language** uses the browser’s language preferences. | Your account, after **Save**. |
| **Account → Profile → Date format** | Uses the language default or a fixed format. Each option shows a sample date. | Your account, after **Save**. |
| **Appearance** icon | Cycles through **System**, **Light** and **Dark**. System follows the device setting. | This browser, across accounts. |

If the language switches back after signing in or reloading, change it under **Profile**. The globe leaves your account preference unchanged. Some screens contain English labels even when you select another language. See [Translations](translations.md) to manage the published messages.

Fixed date formats are `dd.MM.yyyy`, `yyyy-MM-dd`, `dd/MM/yyyy` and `MM/dd/yyyy`. Calendar dates such as birthdays keep their day. Timestamps such as a sign-in time use the viewing device’s time zone.

**Profile** also shows your account ID and the permission keys reported for your session. These are read-only. An administrator manages access through [Roles](roles.md).

## Find records in a grid

To see active employees in alphabetical order, open **Employees**, select the funnel icon and choose `active` under **Status**. Click **Last name**, then **First name**. The arrows show the sort directions and the numbers show which column takes precedence.

| Task | How to do it |
| --- | --- |
| Narrow the results | Use **Quick filter** to show inputs under the column headings. Conditions in different columns must all match. Some grids keep the inputs visible. |
| Enter a value | Type text or a number, choose a listed value, or search for a related record. Use **More options** if the picker has another page. Decimal filters accept a dot as the decimal separator. |
| Filter dates | Choose **Between** and select both days. Select the same day twice to match one day. **From** and **Until** appear when the field supports one-sided ranges. For timestamps, you can also set a time. Select **Apply** if prompted. |
| Remove a condition | Clear the individual input. Use the funnel again to clear all column filters. On grids with a collapsible filter row, this also hides the inputs. Clear a separate **Search** box independently. |
| Change the order | Click a sortable heading to cycle through its available directions and then remove it from the sort. Add up to eight columns. To move a column to the end of the sort order, remove it and add it again. |
| Browse results | Use the page controls below the table. Choose **Rows per page** to change the page size and return to page one. Skeleton starts at 10 by default. A total and a last-page control depend on whether the grid counts records. |

Only supported, permitted columns offer sorting or filtering. A **Search** box, when available, covers the searchable fields. The built-in directory grids use column filters. Some grids remember quick filters when you return to the same view during a session. If a list looks unexpectedly short, clear those filters first.

On pages with a **Refresh** button, select it once to refresh immediately and repeat every five seconds. Select it again to stop. Automatic refresh pauses while the tab is hidden or the grid is busy. An open grid editor can also pause it.

## View and edit a record

Use the eye icon for **View**, the pencil for **Edit**, or the toolbar button to create a record. Hover over an action to check its label. If selection checkboxes are available, select rows to enable the corresponding toolbar actions. Changing pages clears the selection.

On a standalone grid page, opening a standard record view changes the address. You can bookmark that address. Reopening it checks access again and loads the saved record. Unsaved form values are never included in the link. Some grids offer only a table because they need a dedicated screen for editing.

Fill in fields marked with an asterisk. In the standard editor, **Save** becomes available when there are writable values to submit. An update sends only the changed fields. Correct any validation errors and save again. **Delete** asks for confirmation before removing the record.

A picker for related records is editable only when the server allows the assignment and the current selection is complete. If a long list is shown as a read-only summary, saving another field keeps all the existing assignments. To intentionally remove every item from an editable list, clear the selection and save.

Use **Cancel** or the editor’s **Back** button to leave an edit. If asked, choose **Keep editing** or **Discard changes**. The workspace also checks for changes when you switch drawers or move between its pages with browser Back or Forward. Save before signing out or reloading. A session that expires can close the editor without a prompt.

## Arrange a form

On a full-page record editor, open the three-dot **Layout options** menu and choose **Arrange fields**.

1. Choose **Add group**, give it a name and select one, two or three columns.
2. Drag fields into place, or use **Earlier**, **Later** and **Move to group**. Drag groups or move them with the arrow buttons.
3. Choose **Done** to keep the layout and return to the form. Choose **Save** separately to submit record changes.

Removing a group moves its fields to the first group. **Restore default layout** removes custom groups and ordering while keeping your record edits. Layouts are stored in this browser separately for each account, grid and mode. Arranging an edit form leaves the create form unchanged.

## Arrange dashboard widgets

On **Dashboard** or **Users & sessions**, open the page settings menu and select **Widgets**. Drag a visible widget or focus its handle and use the arrow keys. Use the eye button to hide or show a widget. Select **Done** to return to the page.

Widget choices are saved in this browser for your account and that page. Hiding a widget leaves the underlying service running.

## If something is missing

- **No page or action** — Reload after a role change. Ask an administrator to check the frontend page grant and the permissions for the underlying operation.
- **An incompatible application warning** — Tell the administrator which application the warning names. The plugin must be installed on both the frontend and the server with matching API versions.
- **A grid fails to load** — Use **Reload** on the grid. If the problem persists, note the page, action and error message.
- **Layout or theme resets** — Check whether the browser allows local storage. These settings can disappear when site data is cleared.

[Handbook](index.md) · [Directory](directory.md) · [Pages and navigation](navigation.md)

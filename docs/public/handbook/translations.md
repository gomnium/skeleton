# Languages and translations

To change the language you see, use the globe menu or your profile. To change wording for everyone, open **Administration → Translations**. Skeleton ships with English (`en`) as the default language and German (`de`) as a second language.

## Choose your display language

| Where you choose | How long the choice applies |
|---|---|
| Globe menu | Switches immediately and remembers the choice in this browser when local storage is available. |
| Account menu → Profile | Saves a preference for your account. Skeleton reapplies it at sign-in and when it restores your session. |
| Browser language in Profile | Uses the browser’s ordered language preferences when the session loads. |

Before sign-in, Skeleton checks the browser’s saved choice first. At sign-in, your profile or browser language takes precedence. A preference such as `de-AT` can match the available `de` catalog. If no language matches, Skeleton uses the catalog default. Vuetify loads its own labels separately, so an unavailable component language pack can leave some controls in English.

## Edit a message

The editor requires access to the Translations page, the corresponding API endpoints and the `policy:manage` permission. See [Roles and permissions](roles.md) if the page is missing or a save is denied.

1. Expand a language. The percentage shows how many active public messages have current text in that language. A message’s source language counts as complete.
2. Search by key, owner, source text or translated text. **Missing translations only** includes messages whose published text is out of date.
3. Choose a category such as **Common**, **Application**, **Plugin**, **ORM**, **Controller** or **Framework**. Expand an owner group and select the pencil beside a message.
4. Edit the displayed forms. Most messages have just `other`. Preserve named placeholders exactly, including capitalization.
5. Select **Save** to publish the change. The editor reloads the active catalog. Other open sessions can reload the page to pick it up.

For example, search for `directory.employee_delete` in German. A valid value is `{{.Name}} wird aus dem Mitarbeiterverzeichnis entfernt.` The application supplies the employee’s name at display time.

**Save publishes immediately.** To remove an override, clear every form and save. The message then uses its source or fallback text. Synchronizing or restarting preserves the intentional clear. If another editor changes the catalog while the dialog is open, reload the current value before saving again.

## Add or remove a language

Select **Add language**, choose a language from the list or enter a BCP 47 tag such as `fr-CA`, then save. The new language is enabled and initially falls back to the default. Use a tag supported by the browsers your users run. The editor manages translations for registered messages. New message keys are added in source code.

To remove a language added through the editor, expand it and select **Delete language**. Check the tag before confirming. Deletion permanently removes its translations and revision history. The default, bundled, source and fallback languages are protected. German is bundled, so the server rejects its deletion even if the button appears.

## Use machine translation

Manual editing works without a provider. To enable suggestions, open the page settings menu and choose **Translation provider**. Skeleton registers `libretranslate`. Use the full endpoint, for example `https://translate.example.org/translate`. URLs cannot contain embedded credentials, a query or a fragment. Supply an API key or HTTP Basic credentials in the dedicated fields if required.

| Action | Scope and publication |
|---|---|
| **Auto-translate** in a message dialog | Fills the form with a suggestion. Review it and select **Save** to publish. |
| **Auto-translate language** | Processes eligible missing messages across the entire non-default language, including rows hidden by search. Valid results are saved and published in batches without individual approval. |

Only public messages marked for external translation are eligible. The provider receives source text and language tags. Employee records and substituted placeholder values are excluded. Bulk translation preserves existing published text, including outdated translations that need manual review. If interrupted, completed batches remain saved. Run it again to continue, then check the missing entries.

Provider settings saved in Administration take precedence over `SKELETON_TRANSLATION_PROVIDER`, `SKELETON_TRANSLATION_ENDPOINT` and `SKELETON_TRANSLATION_API_KEY`. **Remove** disables machine translation even if those environment variables remain set. Leaving a secret blank preserves it only when the provider, endpoint and username are unchanged. The editor does not return stored secrets. Stored passwords and API keys are encrypted using the host’s `SKELETON_ADMINISTRATION_KEY`. Use a stable, random 32-byte key encoded in standard Base64 and store it separately from the database. A provider without stored credentials does not require this key.

When upgrading an installation with plaintext credentials, stop the server, apply pending migrations, set the key, then run `go run . encrypt-settings` from the Skeleton root. The command also upgrades stored uptime settings. Restart with the same key. Older backups can still contain plaintext. See [Operations](operations.md) before upgrading.

## Add a message to the application

1. Add an entry to the existing `messages` object in `locales/en.json`. Use a stable, lowercase, dotted key such as `directory.welcome`.
2. Optionally add the same key to `locales/de.json`. The source key must exist in the default dictionary or an imported bundle.
3. Increase `revision` in `locales/publication.json`. The publisher rejects changed content at an existing revision.
4. Run `make frontend` from the Skeleton root to publish the bundled catalogs and build the frontend. Rebuild and restart the Go application so it imports the updated embedded dictionaries into the live catalog.

For example, use `Welcome, {{.Name}}.` in English and `Willkommen, {{.Name}}.` in German. Render the message in a Vue component as follows.

```vue
<script setup lang="ts">
import { useTranslate } from '@gomnium/vue'

const t = useTranslate()
</script>

<template>
  <p>{{ t('directory.welcome', undefined, { Name: 'Alex' }) }}</p>
</template>
```

## How publication works

| Catalog | Source | Served manifest |
|---|---|---|
| Bundled | Versioned application dictionaries, Gomnium system labels and the Administration message bundle, published into `frontend/public/assets/locales` by `make locale-publish` | `/assets/locales/manifest.json` |
| Live | Embedded application dictionaries, Gomnium system labels, enabled plugins, registered public metadata and edits stored in PostgreSQL | `/assets/locales/live/manifest.json` |

Gomnium supplies the shared `ui.*` and `actions.*` defaults through `locale/systemtext`. Administration supplies `monitor.role_reviews` with its other plugin messages. To override a shared label in one language, add it to the appropriate host dictionary. If you replace the English source, include matching translations for other languages. A database edit already made in the editor takes precedence over the initial dictionary value for the same revision.

At startup, Skeleton uses `locale/filesystem.Catalog` to synchronize source definitions. It imports initial translations and publishes the live catalog to `var/locales` by default. A changed source revision can make an older translation appear missing. Review and save it again. The browser uses the framework-independent `@gomnium/locale-client` package, checks for a live JSON manifest first and otherwise uses the bundled publication. Only public messages appear in these files.

## Editor API and recovery

Paths in the table are relative to `/api/administration/translations`. Use a signed-in browser session with the required grants. Pass the editor’s `version` as a JSON string wherever requested. The live manifest uses a separate revision range.

| Method | Suffix | Operation |
|---|---|---|
| GET | `?language=de` | Read language totals, entries, provider information and the editor version. |
| PUT | Base path | Save and publish `language`, `key`, `version` and `value` containing the forms. |
| POST | `/languages` | Add and publish a language using `tag` and `name`. |
| DELETE | `/languages` | Remove a language using `tag` and `version`. |
| PUT | `/provider` | Save settings or disable the provider with an empty `provider` value. |
| POST | `/suggest` | Request forms for `key`, `language` and `version` without saving. |
| POST | `/fill` | Translate one batch for `language`. Start with an empty `after` and pass the returned `next` until it is empty. |
| POST | `/sync` | Reconcile installed message definitions and publish the result. |
| POST | `/publish` | Republish the committed database state. |

- **Invalid text or language (400).** Check the language tag and placeholders. A nonempty translation needs an `other` form.
- **Conflict (409).** Reload the editor to get a fresh version. For language changes, check for a duplicate tag or a protected language.
- **Provider save failed (503).** For `administration_key_required`, configure the installation key before saving credentials.
- **Publication failed (503).** A database edit can commit before file publication fails. Check the live directory’s write permissions, inspect the current editor value and retry publication through `/publish`.
- **Language menu fails to load.** Check that the manifest URL returns JSON, then select **Retry loading languages** in the globe menu.

The editor has no file import or export control. Keep versioned source dictionaries in the repository and back up PostgreSQL to preserve live edits.

[Handbook](index.md) · [Workspace](workspace.md) · [Configuration](configuration.md) · [Operations](operations.md)

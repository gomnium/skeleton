# Contributing to the documentation

The documentation lives alongside the Skeleton source in the repository. The shared documentation repository builds the site with Zensical.

## Suggest a correction

1. Open the page you want to improve and select its edit link.
2. Sign in to GitHub if prompted, then update the Markdown source.
3. Describe the correction and use the project’s pull request workflow to submit it.

The pencil action near the page heading and the edit link at the bottom both open that page’s Markdown file. The home page also has an edit link next to **Documentation**.

## Preview locally

From the repository root, create a Python environment and install the documentation dependency:

```sh
python3 -m venv .venv-docs
. .venv-docs/bin/activate
python -m pip install -r requirements-docs.txt
python internal/scripts/build_docs.py serve
```

Open the local URL printed by Zensical. To check the production build:

```sh
python internal/scripts/build_docs.py
```

The helper runs a clean, strict Zensical build.

## Update the home page

The introductory copy is in the front matter of `docs/index.md`. The documentation introduction and guide links are in the Markdown below it.

| File | Purpose |
| --- | --- |
| `docs/index.md` | Home-page text, artwork description, and documentation links. |
| `overrides/product.html` | The home-page layout. |
| `docs/assets/stylesheets/landing.css` | Shared colors, typography, and responsive layout. |
| `docs/assets/images/architects-desk-light.png` | The selected Architect’s desk illustration for light mode. |
| `docs/assets/images/architects-desk-dark.png` | Its matching dark-mode illustration. |
| `zensical.toml` | Navigation, repository links, and Zensical theme configuration. |

## Check your change

Preview the affected page at a narrow and a wide window size. For home-page or theme changes, check both light and dark mode. Confirm that links point to the intended page and keep useful alternative text for the illustration.

The [CI/CD guide](https://github.com/gomnium/skeleton/blob/main/CI_CD.md) describes application checks and image packaging. The [shared Docs repository](https://github.com/gomnium/Docs) builds and publishes the documentation.

## Project versions on the desk

The shared documentation repository owns published version information.

The two drawers serve different purposes. The icon rail links to the projects listed in `project.extra.products` in `zensical.toml`. The adjacent drawer follows the current project's Zensical navigation. At narrow widths, **Projects** opens the product list and the menu button opens the guides.

# Rebrand: Mister Download Manager → Afzalix Download Manager

**Afzalix Download Manager (ADM)** is a personal-use fork of
[Mister Download Manager](https://github.com/anefzaoui/misterdownloadmanager),
rebranded by **Afzal** for his own use.

- Upstream project: https://github.com/anefzaoui/misterdownloadmanager
- Original author: Ahmed Nefzaoui and the Mister Download Manager contributors
- Licence: **GNU General Public License v3.0 or later** (GPL-3.0-or-later) —
  unchanged; see `LICENSE`. The original copyright notices and `ATTRIBUTION.md`
  are kept as they were. This rebrand changes names, branding text and the
  icon only; it claims no ownership of the original software.

## What was renamed (user-visible branding)

- Product name **“Mister Download Manager” → “Afzalix Download Manager”** and the
  abbreviation **MDM → ADM** in:
  - the desktop app’s UI strings (window/dialog titles, menus, About text) in
    `crates/`, kept in sync with the translation catalogs — the project’s own
    `tools/i18n/extract.py` regenerates `i18n/en.tsv` from the code with no
    diff after this rebrand;
  - all translation catalogs `i18n/*.tsv` (source and translated columns) and
    the website translations `i18n/site/*.json`;
  - the browser extension (`extension/`): name, description, menus and popup
    texts in every locale;
  - installers: Inno Setup product name (`tools/installer/mdm.iss` `AppName`,
    so the install folder and shortcuts say “Afzalix Download Manager”), the
    Linux `.desktop` name and macOS bundle display name;
  - Cargo package descriptions, the Windows `ProductName`/`FileDescription`
    resource (`crates/app/build.rs`), and the name Windows shows in
    Settings → Default apps (`REGISTERED_NAME`, kept equal to the installer’s
    `AppName` as the code requires);
  - Android app label (`android/.../strings.xml` `app_name`);
  - `README.md`, `docs/`, and the `website/` pages (titles, headings, text);
  - README badge accent colour changed to the new icon’s brand blue.
- **New icon** (see below) in every size and format the project ships.

## The new icon

- Master vector: `art/afzal-download-manager-icon.svg`; raster exports:
  `art/afzal-download-manager-icon-1024.png` and the app master
  `art/Afzalix Download Manager.png` (1024 px).
- Design: a bold white letter **“A”** whose inner counter is a **downward
  download arrow** cut out of the letter, above a download-tray bar, on a
  rounded-square tile with a deep-blue → teal/cyan gradient, subtle top gloss
  and bottom shading. No text in the icon.
- Generated from the master with the project’s own scripts
  (`tools/icon/build_icon.py`, `tools/android/icons.py`) into:
  `crates/app/assets/icons/app/mdm-{16,20,24,32,48,64,128,256}.png` and
  `mdm.ico`; `extension/icons/icon-{16,32,48,128}.png`;
  `android/app/src/main/res/mipmap-*/ic_launcher.png` (48–192 px);
  `docs/images/logo.png`; `website/favicon.ico`,
  `website/assets/{logo-64.png, logo-640.png, logo-256.webp, favicon-32.png,
  apple-touch-icon.png}`.
- Note: `ATTRIBUTION.md` still credits the *original* icon artwork and its old
  file name — that file is a historical/legal record and was left untouched;
  the old artwork file itself was renamed to `art/Afzalix Download Manager.png`
  and its contents replaced by the new design, with all build-script
  references updated to match.

## What was deliberately NOT renamed (and why)

Renaming any of these would break the build, the updater, browser integration
or stored data, and none of them is the product’s display name:

| Kept as-is | Why |
|---|---|
| Binary/program names `misterdownloadmanager`, `misterdownloadmanager-cli`, `-mcp`, `-nmhost` | Referenced by the installer, portable builds, scripts and the browser native-messaging setup everywhere. |
| Release asset names `MisterDownloadManager-<version>-…` | The built-in updater and release tooling look for exactly these names (see `crates/app/src/update.rs`, `tools/website/build.py`). |
| Crate names `mdm-*`, `libmdm.so`, icon file names `mdm-<size>.png`, `mdm.ico` | Internal Rust workspace identifiers (package names are not user-visible). |
| Native-messaging host name, extension IDs (Firefox `integration@misterdownloadmanager.com`, the Chrome extension key), Windows mutex `MisterDownloadManager.Running`, registry keys `Software\MisterDownloadManager`, ProgIDs `MisterDownloadManager.Torrent/.Magnet`, installer `AppId` GUID | Protocol/identity strings shared between the app, the extension and Windows; changing them breaks browser capture, upgrades and file associations for existing installs. |
| App-data folders and paths (`%APPDATA%\misterdownloadmanager`, Android’s `Download/MisterDownloadManager` folder) | Existing users’ download lists and settings live there. |
| Update/feed URLs and domains (`github.com/anefzaoui/misterdownloadmanager`, `misterdownloadmanager.com`), WinGet ID `AhmedNefzaoui.MisterDownloadManager`, torrent peer name `MisterDownloadManager`, HTTP User-Agent `MisterDownloadManager/<version>` | These point at the upstream project’s infrastructure and protocol identity; updates still come from upstream. |
| Env/build vars such as `MDM_COMMIT`, signing key names (`mdm-release.asc`) | Internal build plumbing, verified against upstream releases. |
| `LICENSE`, `ATTRIBUTION.md`, `funding.json`, workspace `authors` | Legal attribution to the original authors — required by the GPL and by basic credit. |
| `CHANGELOG.md`, `ROADMAP.md` | Historical records of the upstream project; they describe past releases under their original name. A handful of quoted historical strings elsewhere (e.g. a truncated “Open Mister Do…” in one changelog-style translation segment) were likewise left as quotations. |
| Inflected forms of “MDM” inside non-English translations (e.g. German “MDMs”, Quechua “MDMpa”) | Grammar-suffixed forms of the abbreviation in machine-translated catalogs; the English source strings all read “ADM”. |

## Verification done for this rebrand

- `cargo metadata --no-deps` — workspace parses (19 packages).
- `python3 tools/i18n/extract.py` — regenerates `i18n/en.tsv` with **zero**
  diff (the project’s own CI consistency check), and `i18n/en.tsv` contains
  no remaining “MDM”/“Mister”.
- All extension and website JSON files parse as valid JSON.
- Remaining “Mister Download Manager” occurrences exist only in
  `CHANGELOG.md`, `ROADMAP.md`, `ATTRIBUTION.md`, `funding.json` (historical /
  legal, listed above) and in the upstream-credit note at the top of
  `README.md`.

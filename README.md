# Afzalix Download Manager

<p align="center">
  <img src="docs/images/logo.png" alt="Afzalix Download Manager's logo" width="160">
</p>

<h3 align="center">Downloads faster than IDM. Free, forever.</h3>

<p align="center">📖 <b>New here?</b> Start with the <a href="USER-GUIDE.md"><b>User Guide</b></a> — what ADM is, how it works and how to install it, in simple words.</p>

<p align="center">
  <a href="https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest"><img src="https://img.shields.io/badge/Download%20for-Windows-0b5fff?style=flat-square&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0yIDMuNWw4LjUtMS4ydjguMkgyek0xMS41IDIuMkwyMiAuOHY5LjdIMTEuNXpNMiAxMS41aDguNXY4LjJMMiAxOC41ek0xMS41IDExLjVIMjJ2OS43bC0xMC41LTEuNHoiLz48L3N2Zz4%3D" alt="Download for Windows" height="34"></a>
</p>

<p align="center">
  🧩 <b>Browser extension:</b> ADM's extension is not on any store — download the
  <code>-extension-chromium.zip</code> from any
  <a href="https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases">release</a>
  and install it <b>by hand</b> (Developer mode → Load unpacked). It works in Chrome,
  Edge, Brave, Opera, Vivaldi and Helium, and in Firefox
  (<a href="USER-GUIDE.md#the-browser-extension--how-downloads-are-caught">how, step by step</a>).
</p>

<p align="center">
  <sub>⭐ <b>Like it? Give this repository a star.</b> It helps other people find it.</sub>
</p>

<p align="center">
  Windows 10 and 11 (x64, ARM64, 32-bit)<br>
  87 languages · no ads, no trial, no sign-up
</p>

<table align="center">
  <tr>
    <td align="center" width="210"><img src="docs/images/icons/faster.png" width="76" alt=""><h1>5×</h1><b>Faster</b><br><sub>a 1 GB file: 1 s instead of 5.5 s, on a local test server</sub></td>
    <td align="center" width="210"><img src="docs/images/icons/languages.png" width="76" alt=""><h1>+47</h1><b>More languages</b><br><sub>87 instead of IDM's 40</sub></td>
    <td align="center" width="210"><img src="docs/images/icons/free.png" width="76" alt=""><h1>100%</h1><b>Cheaper (free!)</b><br><sub>no licence, no trial, ever</sub></td>
    <td align="center" width="210"><img src="docs/images/icons/torrent.png" width="76" alt=""><h1>Torrent</h1><b>Supported fully</b><br><sub>magnet links, .torrent files, seeding</sub></td>
  </tr>
</table>

<p align="center">
  <a href="https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest"><img src="https://img.shields.io/github/v/release/digitalcomputerstar-dotcom/afzalix-download-manager?logo=github" alt="Latest release of Afzalix Download Manager"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-0b5fff?logo=gnu" alt="GPL-3.0 license"></a>
</p>

| 🚀 [Download](#download) | ⚡ [Why switch](#why-switch-from-idm) | 🖼️ [Screenshots](#screenshots) | ✨ [Getting started](docs/getting-started.md) | 📖 [User Guide](USER-GUIDE.md) | 📜 [Help and tutorials](docs/README.md) |
| --- | --- | --- | --- | --- | --- |

## How it works

- **Faster downloads:** ADM splits each file into parts and downloads several parts at
  the same time, re-balancing them until the last byte.
- **Nothing is lost:** if the connection drops or the computer restarts, Resume
  continues the download from where it stopped — never from zero.
- **Your browser hands downloads to ADM:** with the ADM extension, a click on a
  download link in Chrome, Edge, Firefox, Brave, Opera or Vivaldi opens in ADM,
  with your sign-in from that site.
- **Videos and torrents too:** paste a video page's address and pick a quality;
  paste a magnet link or open a `.torrent` file — all in the same list.
- **You stay in control:** categories with their own folders, queues and a
  scheduler for overnight downloads, and a speed limiter when you need your
  connection for something else.

New to ADM? The **[📖 User Guide](USER-GUIDE.md)** explains all of this step by
step, in simple words.

## Why switch from IDM?

**Same window you know. Your downloads finish sooner. And it costs nothing.**

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/races-dark.svg">
    <img src="docs/images/races-light.svg" alt="Three races. A big 1 GB file: Afzalix Download Manager 1 second, IDM 5.5 seconds, 5 times faster. A small file: instantly versus 3.1 seconds, over 100 times faster. A shaky connection: 1.6 seconds versus 5.4 seconds, 3 times faster." width="880">
  </picture>
</p>

<!-- compare:start -->
| | Afzalix Download Manager | IDM 6.42 |
| --- | --- | --- |
| Download a big file (1 GB) | **1 second** | 5.5 seconds |
| Download a small file | **instantly** | 3.1 seconds |
| Download over a shaky connection | **1.6 seconds** | 5.4 seconds |
| Wait before a download starts | **instantly** | 3.1 seconds |
| Price | **Free, forever** | Paid, after a 30-day trial |
| Ads, nag screens, sign-up | **None** | Registration needed |
| Open source | **Yes** (GPL) | No |
<!-- compare:end -->

Nothing new to learn: the toolbar, the categories, the list of downloads, the progress window and
the browser button are where you expect them. Measured on the same computer, downloading from a
test server on that computer (a loopback test: it times the programs, not an internet connection),
same files, both programs at their default settings ([how we measured](#the-benchmark-in-detail)).

## Download

<p align="center">
  <a href="https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest"><img src="https://img.shields.io/badge/Download%20for-Windows-0b5fff?style=flat-square&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0yIDMuNWw4LjUtMS4ydjguMkgyek0xMS41IDIuMkwyMiAuOHY5LjdIMTEuNXpNMiAxMS41aDguNXY4LjJMMiAxOC41ek0xMS41IDExLjVIMjJ2OS43bC0xMC41LTEuNHoiLz48L3N2Zz4%3D" alt="Download for Windows" height="34"></a>
</p>

On the [download page](https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest), pick
one:

| File | Choose it when |
| --- | --- |
| **`...-setup.exe`** | **Not sure? Take this one.** It installs ADM, connects it to your browser and asks your language. |
| `...-portable.zip` | You want ADM on a USB stick or without installing: unzip and run. Everything stays in its folder. |
| `...-x64.zip` | You want the plain programs without an installer. |
| `...-setup-arm64.exe`, `...-portable-arm64.zip`, `...-arm64.zip` | The same three for **Windows on ARM** (Snapdragon and other ARM PCs). |
| `...-setup-x86.exe`, `...-portable-x86.zip`, `...-x86.zip` | The same three for **32-bit Windows 10**. There, choose your own ffmpeg in **Helpers** for the best video qualities: none is built for it that ADM can check. |
| `...-extension-chromium.zip` | The browser extension (Chrome, Edge, Brave, Opera, Vivaldi — and Firefox by hand): unzip this file and load it by hand, as the [User Guide](USER-GUIDE.md#the-browser-extension--how-downloads-are-caught) shows. |

The ARM64 and 32-bit files come with every release from 0.6.0; **Check for updates** keeps each
copy on its own processor's files.

> [!NOTE]
> Windows may say *"Windows protected your PC"* the first time, because this early version isn't
> code-signed yet. Click **More info**, then **Run anyway**.
>
> Your antivirus flags it? See [Troubleshooting](docs/troubleshooting.md): how to check that your copy is the one from this repository's releases, and report the false alarm.

ADM is **not** on WinGet or in any app store. The only official download is this
repository's [Releases page](https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest) —
any other copy did not come from here.


### Code signing

The builds in this repository's releases are **not code-signed**, so Windows may
warn the first time you run one: click **More info**, then **Run anyway**. Every
release carries a `SHA256SUMS.txt`, so you can check that the files you downloaded
are the ones that were published here.

### Linux, macOS and Android

ADM is made for **Windows only**. There are no Linux, macOS or Android builds in this
repository's releases, and none are planned: the Linux, macOS and Docker release jobs
and the Android build workflows were removed in v0.5.8, at the maintainer's decision.

## 🌍 In your language

Every language Windows 11 offers, **87 in all**. ADM asks on its first start, and you can change
it any time in **View → Language**. Arabic, Hebrew, Persian, Urdu and Uyghur get a fully mirrored,
right-to-left window.

<!-- languages:start -->
<p align="center">
<img src="crates/app/assets/flags/za.svg" width="28" height="21" alt="Afrikaans" title="Afrikaans">
<img src="crates/app/assets/flags/al.svg" width="28" height="21" alt="Shqip (Albanian)" title="Shqip (Albanian)">
<img src="crates/app/assets/flags/et.svg" width="28" height="21" alt="አማርኛ (Amharic)" title="አማርኛ (Amharic)">
<img src="crates/app/assets/flags/sa.svg" width="28" height="21" alt="العربية (Arabic)" title="العربية (Arabic)">
<img src="crates/app/assets/flags/am.svg" width="28" height="21" alt="Հայերեն (Armenian)" title="Հայերեն (Armenian)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="অসমীয়া (Assamese)" title="অসমীয়া (Assamese)">
<img src="crates/app/assets/flags/az.svg" width="28" height="21" alt="Azərbaycan (Azerbaijani)" title="Azərbaycan (Azerbaijani)">
<img src="crates/app/assets/flags/bd.svg" width="28" height="21" alt="বাংলা (Bangla)" title="বাংলা (Bangla)">
<img src="crates/app/assets/flags/es-pv.svg" width="28" height="21" alt="Euskara (Basque)" title="Euskara (Basque)">
<img src="crates/app/assets/flags/by.svg" width="28" height="21" alt="Беларуская (Belarusian)" title="Беларуская (Belarusian)">
<img src="crates/app/assets/flags/ba.svg" width="28" height="21" alt="Bosanski (Bosnian)" title="Bosanski (Bosnian)">
<img src="crates/app/assets/flags/bg.svg" width="28" height="21" alt="Български (Bulgarian)" title="Български (Bulgarian)">
<img src="crates/app/assets/flags/es-ct.svg" width="28" height="21" alt="Català (Catalan)" title="Català (Catalan)">
<img src="crates/app/assets/flags/us.svg" width="28" height="21" alt="ᏣᎳᎩ (Cherokee)" title="ᏣᎳᎩ (Cherokee)">
<img src="crates/app/assets/flags/cn.svg" width="28" height="21" alt="简体中文 (Chinese (Simplified))" title="简体中文 (Chinese (Simplified))">
<img src="crates/app/assets/flags/tw.svg" width="28" height="21" alt="繁體中文 (Chinese (Traditional))" title="繁體中文 (Chinese (Traditional))">
<img src="crates/app/assets/flags/hr.svg" width="28" height="21" alt="Hrvatski (Croatian)" title="Hrvatski (Croatian)">
<img src="crates/app/assets/flags/cz.svg" width="28" height="21" alt="Čeština (Czech)" title="Čeština (Czech)">
<img src="crates/app/assets/flags/dk.svg" width="28" height="21" alt="Dansk (Danish)" title="Dansk (Danish)">
<img src="crates/app/assets/flags/nl.svg" width="28" height="21" alt="Nederlands (Dutch)" title="Nederlands (Dutch)">
<img src="crates/app/assets/flags/gb.svg" width="28" height="21" alt="English" title="English">
<img src="crates/app/assets/flags/ee.svg" width="28" height="21" alt="Eesti (Estonian)" title="Eesti (Estonian)">
<img src="crates/app/assets/flags/ph.svg" width="28" height="21" alt="Filipino" title="Filipino">
<img src="crates/app/assets/flags/fi.svg" width="28" height="21" alt="Suomi (Finnish)" title="Suomi (Finnish)">
<img src="crates/app/assets/flags/ca.svg" width="28" height="21" alt="Français (Canada) (French (Canada))" title="Français (Canada) (French (Canada))">
<img src="crates/app/assets/flags/fr.svg" width="28" height="21" alt="Français (France) (French (France))" title="Français (France) (French (France))">
<img src="crates/app/assets/flags/es-ga.svg" width="28" height="21" alt="Galego (Galician)" title="Galego (Galician)">
<img src="crates/app/assets/flags/ge.svg" width="28" height="21" alt="ქართული (Georgian)" title="ქართული (Georgian)">
<img src="crates/app/assets/flags/de.svg" width="28" height="21" alt="Deutsch (German)" title="Deutsch (German)">
<img src="crates/app/assets/flags/gr.svg" width="28" height="21" alt="Ελληνικά (Greek)" title="Ελληνικά (Greek)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="ગુજરાતી (Gujarati)" title="ગુજરાતી (Gujarati)">
<img src="crates/app/assets/flags/il.svg" width="28" height="21" alt="עברית (Hebrew)" title="עברית (Hebrew)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="हिन्दी (Hindi)" title="हिन्दी (Hindi)">
<img src="crates/app/assets/flags/hu.svg" width="28" height="21" alt="Magyar (Hungarian)" title="Magyar (Hungarian)">
<img src="crates/app/assets/flags/is.svg" width="28" height="21" alt="Íslenska (Icelandic)" title="Íslenska (Icelandic)">
<img src="crates/app/assets/flags/id.svg" width="28" height="21" alt="Bahasa Indonesia (Indonesian)" title="Bahasa Indonesia (Indonesian)">
<img src="crates/app/assets/flags/ie.svg" width="28" height="21" alt="Gaeilge (Irish)" title="Gaeilge (Irish)">
<img src="crates/app/assets/flags/it.svg" width="28" height="21" alt="Italiano (Italian)" title="Italiano (Italian)">
<img src="crates/app/assets/flags/jp.svg" width="28" height="21" alt="日本語 (Japanese)" title="日本語 (Japanese)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="ಕನ್ನಡ (Kannada)" title="ಕನ್ನಡ (Kannada)">
<img src="crates/app/assets/flags/kz.svg" width="28" height="21" alt="Қазақ тілі (Kazakh)" title="Қазақ тілі (Kazakh)">
<img src="crates/app/assets/flags/kh.svg" width="28" height="21" alt="ខ្មែរ (Khmer)" title="ខ្មែរ (Khmer)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="कोंकणी (Konkani)" title="कोंकणी (Konkani)">
<img src="crates/app/assets/flags/kr.svg" width="28" height="21" alt="한국어 (Korean)" title="한국어 (Korean)">
<img src="crates/app/assets/flags/la.svg" width="28" height="21" alt="ລາວ (Lao)" title="ລາວ (Lao)">
<img src="crates/app/assets/flags/lv.svg" width="28" height="21" alt="Latviešu (Latvian)" title="Latviešu (Latvian)">
<img src="crates/app/assets/flags/lt.svg" width="28" height="21" alt="Lietuvių (Lithuanian)" title="Lietuvių (Lithuanian)">
<img src="crates/app/assets/flags/lu.svg" width="28" height="21" alt="Lëtzebuergesch (Luxembourgish)" title="Lëtzebuergesch (Luxembourgish)">
<img src="crates/app/assets/flags/mk.svg" width="28" height="21" alt="Македонски (Macedonian)" title="Македонски (Macedonian)">
<img src="crates/app/assets/flags/my.svg" width="28" height="21" alt="Bahasa Melayu (Malay)" title="Bahasa Melayu (Malay)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="മലയാളം (Malayalam)" title="മലയാളം (Malayalam)">
<img src="crates/app/assets/flags/mt.svg" width="28" height="21" alt="Malti (Maltese)" title="Malti (Maltese)">
<img src="crates/app/assets/flags/nz.svg" width="28" height="21" alt="Māori (Maori)" title="Māori (Maori)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="मराठी (Marathi)" title="मराठी (Marathi)">
<img src="crates/app/assets/flags/np.svg" width="28" height="21" alt="नेपाली (Nepali)" title="नेपाली (Nepali)">
<img src="crates/app/assets/flags/no.svg" width="28" height="21" alt="Norsk bokmål (Norwegian Bokmål)" title="Norsk bokmål (Norwegian Bokmål)">
<img src="crates/app/assets/flags/no.svg" width="28" height="21" alt="Norsk nynorsk (Norwegian Nynorsk)" title="Norsk nynorsk (Norwegian Nynorsk)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="ଓଡ଼ିଆ (Odia)" title="ଓଡ଼ିଆ (Odia)">
<img src="crates/app/assets/flags/ir.svg" width="28" height="21" alt="فارسی (Persian)" title="فارسی (Persian)">
<img src="crates/app/assets/flags/pl.svg" width="28" height="21" alt="Polski (Polish)" title="Polski (Polish)">
<img src="crates/app/assets/flags/br.svg" width="28" height="21" alt="Português (Brasil) (Portuguese (Brazil))" title="Português (Brasil) (Portuguese (Brazil))">
<img src="crates/app/assets/flags/pt.svg" width="28" height="21" alt="Português (Portugal) (Portuguese (Portugal))" title="Português (Portugal) (Portuguese (Portugal))">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="ਪੰਜਾਬੀ (Punjabi)" title="ਪੰਜਾਬੀ (Punjabi)">
<img src="crates/app/assets/flags/pe.svg" width="28" height="21" alt="Runasimi (Quechua)" title="Runasimi (Quechua)">
<img src="crates/app/assets/flags/ro.svg" width="28" height="21" alt="Română (Romanian)" title="Română (Romanian)">
<img src="crates/app/assets/flags/ru.svg" width="28" height="21" alt="Русский (Russian)" title="Русский (Russian)">
<img src="crates/app/assets/flags/gb-sct.svg" width="28" height="21" alt="Gàidhlig (Scottish Gaelic)" title="Gàidhlig (Scottish Gaelic)">
<img src="crates/app/assets/flags/rs.svg" width="28" height="21" alt="Српски (ћирилица) (Serbian (Cyrillic))" title="Српски (ћирилица) (Serbian (Cyrillic))">
<img src="crates/app/assets/flags/rs.svg" width="28" height="21" alt="Srpski (latinica) (Serbian (Latin))" title="Srpski (latinica) (Serbian (Latin))">
<img src="crates/app/assets/flags/lk.svg" width="28" height="21" alt="සිංහල (Sinhala)" title="සිංහල (Sinhala)">
<img src="crates/app/assets/flags/sk.svg" width="28" height="21" alt="Slovenčina (Slovak)" title="Slovenčina (Slovak)">
<img src="crates/app/assets/flags/si.svg" width="28" height="21" alt="Slovenščina (Slovenian)" title="Slovenščina (Slovenian)">
<img src="crates/app/assets/flags/mx.svg" width="28" height="21" alt="Español (México) (Spanish (Mexico))" title="Español (México) (Spanish (Mexico))">
<img src="crates/app/assets/flags/es.svg" width="28" height="21" alt="Español (España) (Spanish (Spain))" title="Español (España) (Spanish (Spain))">
<img src="crates/app/assets/flags/se.svg" width="28" height="21" alt="Svenska (Swedish)" title="Svenska (Swedish)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="தமிழ் (Tamil)" title="தமிழ் (Tamil)">
<img src="crates/app/assets/flags/ru.svg" width="28" height="21" alt="Татар (Tatar)" title="Татар (Tatar)">
<img src="crates/app/assets/flags/in.svg" width="28" height="21" alt="తెలుగు (Telugu)" title="తెలుగు (Telugu)">
<img src="crates/app/assets/flags/th.svg" width="28" height="21" alt="ไทย (Thai)" title="ไทย (Thai)">
<img src="crates/app/assets/flags/tr.svg" width="28" height="21" alt="Türkçe (Turkish)" title="Türkçe (Turkish)">
<img src="crates/app/assets/flags/ua.svg" width="28" height="21" alt="Українська (Ukrainian)" title="Українська (Ukrainian)">
<img src="crates/app/assets/flags/pk.svg" width="28" height="21" alt="اردو (Urdu)" title="اردو (Urdu)">
<img src="crates/app/assets/flags/cn.svg" width="28" height="21" alt="ئۇيغۇرچە (Uyghur)" title="ئۇيغۇرچە (Uyghur)">
<img src="crates/app/assets/flags/uz.svg" width="28" height="21" alt="Oʻzbek (Uzbek)" title="Oʻzbek (Uzbek)">
<img src="crates/app/assets/flags/es.svg" width="28" height="21" alt="Valencià (Valencian)" title="Valencià (Valencian)">
<img src="crates/app/assets/flags/vn.svg" width="28" height="21" alt="Tiếng Việt (Vietnamese)" title="Tiếng Việt (Vietnamese)">
<img src="crates/app/assets/flags/gb-wls.svg" width="28" height="21" alt="Cymraeg (Welsh)" title="Cymraeg (Welsh)">
</p>
<!-- languages:end -->

## Screenshots

Screenshots of the Afzalix Download Manager edition will be added here. Until then,
the [User Guide](USER-GUIDE.md) describes every screen in words.

## What it does

- **Speeds up every download** by fetching parts of the file at the same time, and keeps
  re-balancing until the last byte.
- **Resumes** after a crash, a restart or a dropped connection, without starting over.
- **Site rules**: a User-Agent, extra request headers, a number of connections, "connect the
  way a browser does" and a proxy (none, or one of its own) for every download from a site
  (`*.example.com`): only the sites that need a proxy go through one. A stopped download's
  Properties change its own headers, proxy and connections, and ADM checks it is still the same
  file before it goes on ([how](docs/connections-and-speed.md#site-rules)).
- **Catches downloads from Firefox, Chrome, Edge, Brave, Opera, Vivaldi and Helium** (the
  extension is installed by hand from the release's extension zip), and gives them back to the browser
  when ADM isn't running. Its toolbar button finds **all the images on a page**, at the largest
  size the page lists, filtered by size and type, and sends them to the Link grabber; the
  right-click menu's **Download all links** brings the page's pictures too, hidden until you ask.
- **Downloads videos** from web pages (a button appears just above the video, never over the picture, on many pages before it plays, dark or light as the site is; playlists,
  subtitles, the sound alone), **image galleries** with gallery-dl, and **torrents and magnet links**
  (sequential order, RSS feeds, sharing limits, your own trackers and an optional public tracker list for more peers).
- **Many links at once**: the Link grabber sorts them into packages and extracts the archives
  (zip, 7z, rar) when they're in. Give it an **FTP folder or a web server's "Index of" page** and it
  lists every file in it and its subfolders, keeping the folder tree when they download; paste a
  **Hugging Face model or dataset** or a **GitHub release** and it lists their files, each checked
  against the digest the site publishes. For a big
  `.zip` on a server, **Preview** lists the files inside and downloads only the ones you tick. It takes
  Click'n'Load from link sites, asking once per site, and
  unwraps `thunder://`, `flashget://` and `qqdl://` links to the address inside them. Debrid accounts (Real-Debrid, AllDebrid, Premiumize, TorBox, Mega-Debrid; experimental) download
  file-host links through your own account.
- **Sorts downloads into categories** by file type, each with a folder of its own, or **every
  download in one folder** if you prefer, the categories still sorting the list
  ([how](docs/options.md#save-to)).
- **A list laid out your way**: show, move, resize and sort its columns, **Save To** (the folder
  each download is in) and optional **Download duration** (active time per download) among them,
  choose them and their order in the **Columns** window (from the keyboard too), and filter any
  column ([how](docs/download-list.md)).
- **Downloads overnight** with queues and a scheduler that can wake the computer, then shuts it
  down if you like.
- **Through your VPN only**, if you want: hold every download to one network adapter, with a kill
  switch, and choose an encrypted DNS. Each download shows its server's country.
- **From your phone, or on a server**: control ADM from a phone on your home network, or run it
  without a window on a NAS (Docker, Unraid) ([how](docs/server.md)). **Send to ▸** hands a
  download, or its finished file, to another ADM on your network, found without typing an
  address ([how](docs/remote-control.md#send-downloads-to-a-phone-or-another-computer)). On a Windows Server or a
  virtual machine with no graphics card, it offers a lighter software renderer (Mesa's llvmpipe),
  downloaded only if you say yes ([how](docs/troubleshooting.md#the-window-freezes-or-draws-wrongly)).
- **Works from scripts too**: IDM's command-line switches, a command-line tool, and a local API for other programs ([how](docs/command-line.md)).
- **Speaks aria2's RPC**: AriaNg, browser add-ons made for aria2, NAS tools and scripts send their downloads to ADM, unchanged; off by default, with a secret ([how](docs/aria2-rpc.md)).
- **Works with your AI assistant**: an MCP server lets Claude, Cursor or VS Code list, add, pause and remove your downloads ([set it up](docs/ai-assistants.md)).
- **Leaves you some speed**: limit one download or all of them, only while you're at the computer.
- **Stays out of your game**: while a full-screen game, video or presentation is on, or the screen
  is locked, **Download complete** and ADM's other pop-ups wait, and show when you're back
  ([how](docs/options.md#downloads)).
- **Day and dark mode, and themes**: Classic, Native, High contrast, Metro, Adwaita, Breeze,
  Luna, Aero and Aqua, or your own in a text file ([how](docs/themes.md)). Everything larger, up
  to 200 %, with **View → Interface size**. 87 languages, and a portable version for USB sticks.
- **Works from the keyboard and with screen readers** (Narrator, NVDA): every window, dialog and
  menu ([the keys](docs/keyboard-shortcuts.md)).
- **No ads, no trial, no account**. Free and open source.

Step by step: [your first download](docs/guide-first-download.md) ·
[catch every browser download](docs/guide-catch-browser-downloads.md) ·
[download overnight](docs/guide-download-overnight.md) ·
[download a video](docs/guide-video-from-page.md) · [all help pages](docs/README.md)

---

## The benchmark in detail

Both programs downloaded the same files from the same local test server
([labserver](crates/labserver)), with the network trouble each scenario names: seven runs each,
both at their default settings. ADM finished first in **all seven scenarios**; every difference is
statistically significant (Mann-Whitney p < 0.001), and ADM used less CPU in every one.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/bench-time-dark.svg">
    <img src="docs/images/bench-time-light.svg" alt="Time to finish a download in seconds, Afzalix Download Manager versus IDM, in seven scenarios" width="880">
  </picture>
</p>

On a server that allows only two connections, ADM used 2 and still finished first; IDM opened 480.
The full table, the machine and the raw data: [docs/bench/run5/REPORT.md](docs/bench/run5/REPORT.md).
The harness is in [tools/bench](tools/bench), so anyone can run it again.

## Not a reverse-engineering project

ADM is an independent, clean-room program. It is a new implementation of a familiar way of
working, not a copy of anyone's software.

- **No one else's code or assets.** It contains no code, binaries, artwork, icons, sounds or
  text from Internet Download Manager, nor code from any other download manager. The app icon
  was made for ADM with ChatGPT (OpenAI's image generation); the other icons come from openly
  licensed sets ([ATTRIBUTION.md](ATTRIBUTION.md)).
- **Nothing taken apart.** No IDM file was ever disassembled, decompiled, debugged, patched or
  inspected below its user interface, and its licensing, trial and registration were never
  touched or bypassed.
- **Learned as a user learns.** What ADM does was learned from IDM's public documentation and
  help pages, its public screenshots, and by using a licensed copy as a black box: downloading
  test files from our own test server ([labserver](crates/labserver)) and watching what reached
  the network and the screen.
- **Built on public standards.** The download engine follows the HTTP specifications (RFC 9110,
  RFC 9112) and was designed, tested and measured independently. Its speed comes from its own
  design, which the benchmark shows.
- **Not affiliated.** ADM isn't affiliated with, endorsed by or connected to Tonec Inc.
  "Internet Download Manager" and "IDM" are trademarks of their owner, named here only to
  describe the layout people already know and to compare the two programs.

## For developers

<details>
<summary><b>Build from source</b></summary>

Requires Rust stable 1.98 or later (the MSVC toolchain on Windows), and for the engine's
browser-like connection (BoringSSL, built from source): CMake, LLVM's libclang and, on Windows,
NASM (`winget install Kitware.CMake LLVM.LLVM NASM.NASM`; on Linux `cmake` and
`libclang-dev`; on macOS Xcode's command line tools and `cmake`).
`cargo build -p mdm-app --no-default-features` builds the app without it (a site that refuses ADM's
own connection then stays refused).

```
cargo build --release
cargo test
```

This makes `misterdownloadmanager.exe` (the app), `misterdownloadmanager-cli.exe` (headless
command line), `misterdownloadmanager-mcp.exe` (the MCP server for AI assistants) and
`misterdownloadmanager-nmhost.exe` (the browser host) in `target\release\`.
`tools\installer\build.ps1` builds the installer and both zips into `target\dist\` (needs
[Inno Setup 6.3](https://jrsoftware.org/isinfo.php) or later), for x64; `-Arch arm64` or
`-Arch x86` for Windows on ARM or 32-bit Windows (after `rustup target add
aarch64-pc-windows-msvc` or `i686-pc-windows-msvc`). `tools/installer/build-linux.sh` builds the
Linux files for the machine's own processor (x86-64 or ARM64). A `vX.Y.Z` tag does all of them
on GitHub Actions and publishes the release.

Browser integration from a build: register the native messaging host with
`target\release\misterdownloadmanager-nmhost.exe --register` (undo with `--unregister`), then in
`chrome://extensions` or `edge://extensions` turn on Developer mode, **Load unpacked** and pick
the `extension/` folder (its ID is always `oogbclbbninliongijffeeggalppliok`).

</details>

<details>
<summary><b>Layout and tools</b></summary>

A Cargo workspace (edition 2024); [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains how the
pieces fit.

| Crate | What it is |
|---|---|
| [`mdm-engine`](crates/engine) | The download engine: segmentation, connections, resume, limits |
| [`mdm-app`](crates/app) | The desktop app (egui), and `--headless` for servers |
| [`mdm-cli`](crates/cli) | Headless downloads from the command line |
| [`mdm-mcp`](crates/mcp) | The MCP server, for AI assistants |
| [`mdm-nmhost`](crates/nmhost) | The browser's native messaging host |
| [`mdm-ipc`](crates/ipc) | Talking to a running app; shared capture rules; the extension's IDs |
| [`mdm-remote`](crates/remote) | The remote control: the HTTPS server and page a paired phone uses, and Send to device (pairing with another ADM, discovery, file handover) |
| [`mdm-aria2`](crates/aria2) | aria2's JSON-RPC over HTTP and WebSocket, so aria2's programs (AriaNg, add-ons, scripts) hand downloads to ADM |
| [`mdm-crash`](crates/crash) | Crash and freeze reports: the monitor, minidumps, stacks |
| [`mdm-debrid`](crates/debrid) | Debrid accounts through the services' official APIs |
| [`mdm-extract`](crates/extract) | Archive extraction (zip, tar, gz, xz; 7z and RAR through 7-Zip; in place through HatchZip) |
| [`mdm-geo`](crates/geo) | A server's country, from an IP table on this computer |
| [`mdm-tools`](crates/tools) | yt-dlp and ffmpeg for video pages, gallery-dl for galleries |
| [`mdm-torrent`](crates/torrent) | BitTorrent through librqbit |
| [`mdm-labserver`](crates/labserver) | An HTTP test server with fault injection, for tests and benchmarks |

| Tool | What it does |
|---|---|
| `tools\dev\check-cross.ps1` | Checks the code for Linux and macOS from Windows (with [Zig](https://ziglang.org) as the C compiler) |
| `node tools/extension/e2e.mjs` | The browser extension in real Chrome, Brave, Edge and Firefox, headless: a link's download must reach ADM (or another ADM, a server); on Windows and Linux |
| `python tools/i18n/extract.py` | Lists every interface text in `i18n/en.tsv` (CI checks it matches the code) |
| `python tools/i18n/translate.py` | Translates what the catalogs lack (checks every row in code) |
| `python tools/installer/languages.py` | The installer's messages in every language |
| `node tools/readme/build.mjs` | This page's pictures, comparison table and flags, from the benchmark data |
| `tools\lab\docs-shots.ps1` | The screenshots, from a separate test instance (`/show <window>` opens each window), off the screen |
| `python tools/shots/make.py` | The help pages' pictures, from one list (`tools/shots/shots.toml`): shot, cropped, annotated, lossless WebP; `make.py check` keeps them in step |
| `tools/lab/wsl/` | A WSL2 machine that builds ADM for Linux in minutes and shoots its windows on a virtual screen ([README](tools/lab/wsl/README.md)) |
| `tools\lab\progress-shots.ps1` | The progress window of a video (yt-dlp) and of a torrent, from a swarm on this computer (`cargo run -p mdm-torrent --example swarm`) |
| `python tools/website/build.py --serve` | misterdownloadmanager.com into `target/site` (help pages from `docs/`, news from the CHANGELOG, FAQ and legal pages from `website/content/`), served on http://127.0.0.1:8765; GitHub Pages publishes it (`pages.yml`) |
| `website/ratings/`, `website/markdown/` | The website's two Cloudflare Workers: the visitors' star ratings ([README](website/ratings/README.md)), and Markdown for AI tools and agents ([README](website/markdown/README.md)). Every page of the site also has a Markdown version (`/download.md` beside `/download.html`), and the site publishes `llms.txt`, an API catalog and an MCP server card: [For AI tools and agents](https://misterdownloadmanager.com/agents.html) |
| `python tools/readme/social.py` | The repository's social preview card (`docs/images/social-preview.png`) |
| `MDM_FIT_AUDIT=<file>` | Lists every text that doesn't fit its window or runs over another, for checking a translation |
| `MDM_OFFSCREEN=1` | Opens every window off the screen, without focus, tray icon or sound (screenshots and checks) |
| `MDM_TEST_TRASH_DIR=<folder>` | Tests only: archives deleted after extracting go into this folder, never into the real Recycle Bin or Trash |
| `MDM_TEST_7ZIP=<program>\|none` | Tests only: the 7-Zip program to use for 7z and RAR archives, or `none` to act as if 7-Zip weren't installed |
| `MDM_TEST_HATCHZIP=<program>\|none` | Tests only: the HatchZip program to use (extraction in place), or `none` to act as if HatchZip weren't installed |

</details>

## Status and helping out

ADM is young: the engine, the main window and the browser integration are solid on Windows and
Linux, and some corners are still "good enough for now".

- **Translations are machine-made.** Rows marked `#, machine` in [`i18n/`](i18n) wait for a
  native speaker; fixing one is a one-line pull request ([how](docs/languages.md)). Malay's
  menus, toolbar and download-list columns have been reviewed by a native speaker.
- Not yet: code signing. The macOS builds are untested; on Linux, screen readers (Orca) and
  Flatpak browsers aren't supported yet.

Bug reports are welcome in
[Issues](https://github.com/anefzaoui/misterdownloadmanager/issues/new/choose): **Help → Report a problem**
in the app fills in your version and system. Ideas are welcome in
[Discussions](https://github.com/anefzaoui/misterdownloadmanager/discussions/categories/ideas). Pull requests are accepted under the same licence: start with [CONTRIBUTING.md](CONTRIBUTING.md).
How the project is run, from reviews to releases, is in [GOVERNANCE.md](GOVERNANCE.md), and everyone
who takes part follows the [Code of conduct](CODE_OF_CONDUCT.md).

## Made possible by these amazing humans

Everyone who sent a pull request, opened an issue or joined a conversation here: thank you. People
with pull requests first, then issues, then comments; [the website](https://misterdownloadmanager.com/contributors.html)
shows what each one did.

<!-- contributors:start (python tools/contributors.py readme) -->
<p>
<a href="https://github.com/AzureKnigh7" title="AzureKnigh7"><img src="art/contributors/azureknigh7.png" width="48" height="48" alt="AzureKnigh7"></a>
<a href="https://github.com/specailm5" title="specailm5"><img src="art/contributors/specailm5.png" width="48" height="48" alt="specailm5"></a>
<a href="https://github.com/osunday" title="osunday"><img src="art/contributors/osunday.png" width="48" height="48" alt="osunday"></a>
<a href="https://github.com/SwiftyPop" title="SwiftyPop"><img src="art/contributors/swiftypop.png" width="48" height="48" alt="SwiftyPop"></a>
<a href="https://github.com/mfat" title="mfat"><img src="art/contributors/mfat.png" width="48" height="48" alt="mfat"></a>
<a href="https://github.com/praveenkumar2K06" title="praveenkumar2K06"><img src="art/contributors/praveenkumar2k06.png" width="48" height="48" alt="praveenkumar2K06"></a>
<a href="https://github.com/shreeramncity" title="shreeramncity"><img src="art/contributors/shreeramncity.png" width="48" height="48" alt="shreeramncity"></a>
<a href="https://github.com/AwesomeIronman" title="AwesomeIronman"><img src="art/contributors/awesomeironman.png" width="48" height="48" alt="AwesomeIronman"></a>
<a href="https://github.com/Maldo-0750" title="Maldo-0750"><img src="art/contributors/maldo-0750.png" width="48" height="48" alt="Maldo-0750"></a>
<a href="https://github.com/Twig6943" title="Twig6943"><img src="art/contributors/twig6943.png" width="48" height="48" alt="Twig6943"></a>
<a href="https://github.com/ADIxxDEV" title="ADIxxDEV"><img src="art/contributors/adixxdev.png" width="48" height="48" alt="ADIxxDEV"></a>
<a href="https://github.com/crse" title="crse"><img src="art/contributors/crse.png" width="48" height="48" alt="crse"></a>
<a href="https://github.com/dhrubo11" title="dhrubo11"><img src="art/contributors/dhrubo11.png" width="48" height="48" alt="dhrubo11"></a>
<a href="https://github.com/Drigva" title="Drigva"><img src="art/contributors/drigva.png" width="48" height="48" alt="Drigva"></a>
<a href="https://github.com/EnderDobra" title="EnderDobra"><img src="art/contributors/enderdobra.png" width="48" height="48" alt="EnderDobra"></a>
<a href="https://github.com/farjanatech" title="farjanatech"><img src="art/contributors/farjanatech.png" width="48" height="48" alt="farjanatech"></a>
<a href="https://github.com/gowzee" title="gowzee"><img src="art/contributors/gowzee.png" width="48" height="48" alt="gowzee"></a>
<a href="https://github.com/husnainahmedrana" title="husnainahmedrana"><img src="art/contributors/husnainahmedrana.png" width="48" height="48" alt="husnainahmedrana"></a>
<a href="https://github.com/justnxhom" title="justnxhom"><img src="art/contributors/justnxhom.png" width="48" height="48" alt="justnxhom"></a>
<a href="https://github.com/mayankmohan1992" title="mayankmohan1992"><img src="art/contributors/mayankmohan1992.png" width="48" height="48" alt="mayankmohan1992"></a>
<a href="https://github.com/Mpsp4321" title="Mpsp4321"><img src="art/contributors/mpsp4321.png" width="48" height="48" alt="Mpsp4321"></a>
<a href="https://github.com/sadatdaniel" title="sadatdaniel"><img src="art/contributors/sadatdaniel.png" width="48" height="48" alt="sadatdaniel"></a>
<a href="https://github.com/SHURmanizer" title="SHURmanizer"><img src="art/contributors/shurmanizer.png" width="48" height="48" alt="SHURmanizer"></a>
<a href="https://github.com/Uyaii" title="Uyaii"><img src="art/contributors/uyaii.png" width="48" height="48" alt="Uyaii"></a>
<a href="https://github.com/Volcanify" title="Volcanify"><img src="art/contributors/volcanify.png" width="48" height="48" alt="Volcanify"></a>
<a href="https://github.com/Zekidt" title="Zekidt"><img src="art/contributors/zekidt.png" width="48" height="48" alt="Zekidt"></a>
<a href="https://github.com/Stark-0505" title="Stark-0505"><img src="art/contributors/stark-0505.png" width="48" height="48" alt="Stark-0505"></a>
<a href="https://github.com/dr-strange15" title="dr-strange15"><img src="art/contributors/dr-strange15.png" width="48" height="48" alt="dr-strange15"></a>
</p>
<!-- contributors:end -->

## ⭐ Star this repository

If ADM saves you time, a star on **this** repository is the quickest way to say so,
and it helps the next person find a free download manager.

## Licence and credits

**Personal-use rebrand.** Afzalix Download Manager is a renamed fork of
[Mister Download Manager](https://github.com/anefzaoui/misterdownloadmanager)
by Ahmed Nefzaoui and its contributors, rebranded by Afzal for his
own use. All credit for the software itself goes to the original authors;
the code is unchanged apart from the name, branding and icon. It remains
free software under the **GNU General Public License v3.0 or later**
(see `LICENSE`), exactly like the original. Details of what was renamed —
and what was deliberately kept — are in [REBRAND.md](REBRAND.md).

Copyright (c) 2026 Ahmed Nefzaoui. Afzalix Download Manager is free software under the
[GNU General Public License, version 3](LICENSE) or (at your option) any later version.

Built on [egui](https://github.com/emilk/egui) through
[storytold's forks](https://github.com/storytold/egui) and
[storytold/craft-libs](https://github.com/storytold/craft-libs) (MIT OR Apache-2.0),
[librqbit](https://github.com/ikatson/rqbit) (Apache-2.0),
[zip](https://github.com/zip-rs/zip2) (MIT), and [yt-dlp](https://github.com/yt-dlp/yt-dlp)
(Unlicense, run as a separate program; as are 7-Zip for 7z and RAR archives, and
[HatchZip](https://github.com/xevrion/hatchzip) (MIT OR Apache-2.0) when installed). Flags from
[flag-icons](https://github.com/lipis/flag-icons) (MIT); pictures drawn with
[rough.js](https://roughjs.com/) (MIT) in [Patrick Hand](https://fonts.google.com/specimen/Patrick+Hand)
(SIL OFL) and [Vega-Lite](https://vega.github.io/vega-lite/) (BSD-3). Bundled icons and artwork
keep their own licences, listed in [ATTRIBUTION.md](ATTRIBUTION.md).

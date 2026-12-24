# Afzalix Download Manager (ADM) — User Guide

*Ye guide aap ko batayegi ke Afzalix Download Manager kaise kaam karta hai aur aap isay
rozana kaise istemal kar sakte hain — bilkul asaan lafzon mein.*

**Afzalix Download Manager (ADM)** is a free download manager for Windows. It makes
downloads faster, it never loses a download when your connection
drops, and it can catch downloads straight from your browser. There are no ads, no
trial and no account to make.

ADM is a personal-use renamed edition of the open-source
[Mister Download Manager](https://github.com/anefzaoui/misterdownloadmanager) —
see the note at the top of the [README](README.md) and [REBRAND.md](REBRAND.md).
It is free software under the GNU General Public License v3.0 or later
(see [LICENSE](LICENSE)).

---

## How ADM works — in simple words

- **Many connections at once.** A normal browser download uses one connection.
  ADM splits the file into parts and downloads several parts at the same time,
  then keeps re-balancing them until the last byte. That is why downloads finish
  sooner.
- **Resume — start again from the same place.** If your internet drops, the
  computer restarts, or ADM closes, the download does **not** start from zero.
  Open ADM again and press Resume — it continues from where it stopped.
- **The browser hands downloads to ADM.** With the ADM browser extension, when
  you click a download link in your browser, ADM takes over the download with
  your sign-in (cookies) from that site, so links that need a login still work.
  If ADM is not running, the browser keeps the download itself.
- **Everything in one list.** All your downloads — files, videos, torrents —
  live in one window, sorted into categories, with speed, size and time left
  shown for each one.

## Install on Windows

1. Open the [**Releases**](https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases) page of this repository.
2. Download the file whose name ends in **`-setup.exe`** (for most computers).
   Not sure? This is the right choice — it installs ADM and sets up the browser
   connection for you.
   - If you do not want to install anything, download the file ending in
     **`-portable.zip`**, unzip it anywhere (even a USB stick) and run the
     program from there. Everything stays inside that folder.
   - On a Windows-on-ARM computer (Snapdragon), take the files with **`arm64`**
     in the name; on old 32-bit Windows 10, take the ones with **`x86`**.
3. Run the setup file and follow the simple steps. Keep
   **"Set up browser integration"** ticked — you need it for the browser
   extension below.
4. **Windows may say "Windows protected your PC"** (SmartScreen). ADM's builds
   are not code-signed, so Windows warns about programs it does not know.
   Click **More info**, then **Run anyway**.

**First run:** ADM asks your language (87 languages are included, Urdu too) and
offers two small helper programs — **yt-dlp** (for video downloads) and
**ffmpeg** (for joining video and sound). Let ADM install them when it asks;
you only do this once.

ADM is Windows-only; there are no Linux or macOS builds.

## The browser extension — how downloads are caught

The extension connects your browser to ADM. ADM's extension is not on any
store: it comes from the same Releases page as the app, and you install it by
hand. It keeps the original project's extension ID, so it connects to ADM
exactly as the store copy did. The by-hand way takes two minutes:

1. Install ADM with the setup (above) — this installs the small helper the
   browser talks to.
2. Download the file ending in **`-extension-chromium.zip`** from the
   [Releases](https://github.com/digitalcomputerstar-dotcom/afzalix-download-manager/releases)
   page and unzip it.
3. **Chrome, Edge, Brave, Opera, Vivaldi:** open `chrome://extensions`
   (or `edge://extensions` / `brave://extensions`), turn on **Developer mode**,
   click **Load unpacked** and choose the unzipped folder.
4. **Firefox:** the same zip's files can be loaded from
   `about:debugging` → **This Firefox** → **Load Temporary Add-on...** —
   note Firefox keeps a hand-loaded add-on only until it restarts.
   ADM's own **"Add Afzalix Download Manager to your browser"** window also
   walks you through these steps for each browser it finds.

Now, when you click a download link in the browser, ADM opens its
**Download File Info** window: check the file name and folder, then click
**Download Now** — or **Download Later** to put it in the queue.
The extension's toolbar button can also grab **all the images of a page**, and
its right-click menu has **Download all links** for a whole page.

## Everyday use

- **Add a link by hand:** copy the file's address, click **Add URL** on the
  toolbar (or press **Ctrl+N**), paste it, and click OK. If the clipboard
  already holds an address, it is filled in for you.
- **Paste many links:** use the **Link grabber** — paste a list of links (or a
  whole web page address) and ADM sorts the files into packages for you. It
  also works with an FTP folder page and lists the files inside big `.zip`
  files so you can tick only the ones you want.
- **Pause and Resume:** select a download and use the toolbar buttons. Pause
  when you need your full internet speed for something else; Resume continues
  from the same place — even after a restart.
- **Categories:** downloads are sorted by type — Compressed, Documents, Music,
  Programs, Video, Torrents and General — each with its own folder. The left
  pane shows one category at a time.
- **Queues:** a queue runs downloads one after another, a few at a time.
  **Start Queue / Stop Queue** are on the toolbar. The built-in
  **Main download queue** is where "Download Later" files wait.
- **Scheduler:** open **Scheduler** from the toolbar to start and stop queues
  by the clock — for example, download all night and stop in the morning. It
  can even shut the computer down when the queue is finished.
- **Speed limiter:** if a download is taking all your speed, limit one
  download or all of them (Downloads menu / Options). You can also tell ADM
  to limit speed only while you are using the computer.

## Video downloads

1. Copy the video page's address (YouTube, Vimeo, TikTok, Facebook, Instagram
   and many more sites work).
2. **Add URL** (Ctrl+N) and paste it — or use
   **Tasks → Download video from a page...** and click **Look up**.
3. Pick the quality you want (the sizes are shown), choose subtitles if you
   need them, and click **Download Now**.
4. Playlists work too, and you can take only the sound (MP3) if you choose it.

ADM uses **yt-dlp** to find the video and **ffmpeg** to join video and sound
for the higher qualities. ADM offers both helpers itself and checks them
before use — see "First run" above.

## Torrents and magnet links

- Paste a **magnet link** into Add URL, or open a `.torrent` file with ADM —
  the **Add torrent** window opens.
- Choose the folder and which files of the torrent you want, then start.
- Torrents download in parts like normal downloads, can be paused and
  resumed, and you can set sharing (seeding) limits in Options.

## Where do my files go?

- Each category has its own folder. When you start a download, the
  **Download File Info** window shows the folder — change it there for that
  one download if you like.
- **Change the folder for good:** open **Options → Save to**, pick the
  category, and set **Default download directory** (type the path or click
  **Browse**).
- You can also make every download go into one single folder: in
  **Options → Save to**, tick **"Save every download in General category's
  folder"** and set General's folder. The categories still sort your list.

## Questions and answers (FAQ)

**The download stopped because my internet went off. Is it lost?**
No. Open ADM and press **Resume** — it continues from where it stopped. ADM
checks the file is still the same on the server before it goes on.

**Windows says "Windows protected your PC". Is ADM safe to run?**
This warning (SmartScreen) appears because these builds are not code-signed —
Windows shows it for many small free programs. If you downloaded ADM from this
repository's Releases page, click **More info → Run anyway**. Every release
also has a `SHA256SUMS.txt` file so the downloads can be checked.

**The browser is downloading the file itself, not ADM. Why?**
The extension is missing or off, or ADM is not running. Check the extension
is installed and turned on (see above), and start ADM. If ADM is closed, the
browser keeps the download — that is by design.

**Can I download at night and stop in the morning?**
Yes — put the downloads in a queue and set times in the **Scheduler**
(toolbar → Scheduler).

**Is ADM really free?**
Yes. No ads, no trial, no sign-up. ADM is open-source software under the
GPL-3.0 licence.

**Where can I learn more?**
The full help is in the [docs](docs/) folder — start with
[Getting started](docs/getting-started.md) and
[your first download](docs/guide-first-download.md).

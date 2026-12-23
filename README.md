# Afzalix Download Manager

Free, open-source (GPL-3.0) IDM-style video + file download manager for Windows,
with a browser extension. IDM-style kaam, apni pehchan ke saath.

![License: GPL-3.0](https://img.shields.io/badge/License-GPL--3.0-blue.svg)

## Features

- **Proper desktop app** — apni window, installer setup, categories tree, downloads table
- **Video button** — kisi bhi website par video par **"⬇ Download this video"** button, click par quality menu
- **Extension popup** — page par mili videos/files ki list, ek click download
- **Grabber** — page ke saaray download links ek saath queue mein
- **Right-click menu** — *Download with Afzalix Download Manager* / *Download all links*
- **Browser download catch** — Chrome download khud app mein aa jata hai (ON/OFF popup se)
- **Segmented fast download** — 16 connections (1–32), pause/resume, resume capability check
- **Queue + Scheduler** — Start/Stop queue, time set karke queue khud start
- **Batch download** — bohat saaray links, ya `file*.zip` number pattern
- **Quality select** — 1080p / 720p / 480p / audio-only, HLS (.m3u8) streams, live Stop & Save
- **Progress window** — segments, speed graph, time left, transfer rate
- **Properties, Export/Import list, speed limiter, proxy, site login**
- **Categories** — Video / Music / Documents / Compressed / Programs alag folders
- Complete honay par sound, chaho to computer shutdown option

## Download & Install

1. [Releases](../../releases) se **installer** download karke install karein
   (ya portable `.exe` seedha chalayein). SmartScreen aaye to *More info → Run anyway*
   — ye is liye aata hai ke installer par paid code-signing certificate nahi hai.
2. **Extension:** release se extension zip download karke unzip karein, phir Chrome mein
   `chrome://extensions` → **Developer mode** ON → **Load unpacked** → extension folder.
3. **Video Engine:** YouTube jaisi sites ke liye app mein **Video Engine** button ek dafa
   dabayein — mashhoor open-source [yt-dlp](https://github.com/yt-dlp/yt-dlp) free install ho jata hai.
   Direct MP4/HLS downloads is ke baghair bhi chalte hain.

Downloads `Downloads\Afzalix Download Manager\` ke category folders mein jati hain.

## Limits (sach baat)

- DRM sites (Netflix, Prime waghera) ki video download nahi hogi — har downloader ke saath aisa hai.
- HLS video `.ts` banti hai; computer par ffmpeg ho to app `.mp4` bana deta hai.
- Sirf wohi content download karein jis ki aap ko ijazat ho.

## Privacy

App sirf aap ke computer par chalta hai (extension bridge `127.0.0.1` par).
Koi account nahi, koi tracking nahi, koi data bahar nahi jata.

## Build from source

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails build -platform windows/amd64 -nsis
```

## Mister Download Manager walay functions

Mister/Afzal Download Manager ke functions check karke ye sab is mein hain:
segmented parallel download + resume, browser extension (video button,
quality menu, download catch, grabber, gallery), video page download
(yt-dlp + ffmpeg engine), HLS live capture, **torrent/magnet**, categories
apnay folders ke saath, queue + scheduler, speed limiter, batch download,
properties/progress window, confirmation dialog, dark theme, multi-select,
keyboard shortcuts (Ctrl+N, Ctrl+F, Ctrl+A, Delete), command line se link
add, check for updates, proxy, shutdown when done.

Abhi nahi hain: 87 languages, debrid, aria2 RPC, remote control server —
ye chahiyein to bata dein, aglay version mein aa jayenge.

## Code signing / certified

Abhi installer **code-signed nahi** hai, is liye Windows pehli dafa
"Windows protected your PC" dikha sakta hai — **More info → Run anyway**.
Har release ke saath `SHA256SUMS.txt` aata hai taake koi bhi check kar sakay
ke file asal wahi hai jo yahan publish hui. Free open-source code signing
(SignPath Foundation) ke liye project ki public pehchan (stars/users) chahiye
hoti hai; pehchan bante hi apply karenge.

## Licence

[GPL-3.0](LICENSE) — Copyright (c) 2026 Muhammad Afzal.
Kuch hisse (icon, extension ke tareeqay) Afzal Download Manager /
[Mister Download Manager](https://github.com/anefzaoui/misterdownloadmanager) (GPL-3.0) se liye/adapt kiye gaye hain, un ka credit yahin mehfooz hai.

---
name: aria2 RPC
title: Use ADM as an aria2 RPC server
headline: Made for aria2? It works with ADM.
line: AriaNg, browser add-ons made for aria2, NAS tools and scripts send their downloads to ADM, unchanged.
lede: Many programs hand downloads to aria2 over its JSON-RPC. ADM answers the same calls, so AriaNg, the add-ons and userscripts made for aria2, NAS dashboards and your scripts send their downloads to ADM instead, with nothing to change on their side but the address and the secret.
description: Afzalix Download Manager answers aria2's JSON-RPC over HTTP and WebSocket, so AriaNg, aria2 browser add-ons, NAS tools and scripts can add, pause and remove its downloads. Off by default, with a secret.
group: network
order: 235
since: 0.6
where: Options → Remote → aria2 RPC...
help: aria2-rpc.md
---

## aria2's calls, ADM's downloads

Turn it on in **Options → Remote → aria2 RPC...**, then give a program the address
(`http://127.0.0.1:6800/jsonrpc`, aria2's own port) and the secret ADM made. It adds downloads,
magnet links and `.torrent` files, sees the list, pauses, resumes and removes, as it would with
aria2. Over a WebSocket, ADM tells it when a download starts, pauses, finishes or fails.

A download added this way is like any other in ADM: its category and folder, its place in the
list, the speed limits and queues, the notice when it's done. The options programs send come
along: the folder and file name, the headers and cookies, the Referer and User-Agent, the
number of connections, a proxy, a speed limit, a torrent's files, a checksum to check.

## AriaNg, add-ons and scripts

**AriaNg**, the web page many people use to control aria2, shows ADM's downloads and adds to them:
point its RPC settings at ADM and tick **Let web pages use it**. Browser add-ons that send their
downloads to aria2 send them to ADM the same way, and a script needs a few lines of JSON. NAS
users set it with `MDM_ARIA2=on` on [a server without a window](/features/server.html).

## Locked down by default

It is off until you turn it on. Every call needs the secret, and a program that guesses wrong is
slowed down. It answers only this computer unless you allow your local network, and web pages of
other sites can't use it unless you say so, and even then only with the secret. Nothing it is sent
ever runs a command, and its answers never show a download's cookies or headers.

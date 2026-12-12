This is a native Discord desktop client for Windows with its own renderer instead of a browser, covering chat, friends, servers, forums, voice and QR login.

<p align="center"><img src="docs/screenshot.png" alt="Screenshot" width="49%"> <img src="docs/screenshot-tabs.png" alt="Screenshot with channel tabs" width="49%"></p>

- Low memory use and fast startup.
- Frameless window with the familiar layout: server rail, channels, chat and member list.
- Markdown, code blocks, spoilers, embeds, reactions, emoji, stickers and GIFs.
- Log in with email and password or by scanning a QR code; the token is kept in the Windows credential store.

## Build

Needs Go, MinGW-w64 GCC, pkg-config, the libopus static library and the MSYS2 `mingw-w64-ucrt-x86_64-rnnoise` package. Run `build.cmd`; the program is written to `bin\`. Captcha challenges use the WebView2 runtime. Inline video playback uses the Windows Media Foundation decoders that ship with the OS; on Linux it uses `ffmpeg` and `ffprobe` from `PATH` or, when absent, downloads a pinned, checksum-verified static build into its config folder the first time a video is played; on Android videos open in the browser.

## Caveat

Using a third-party client on a user account is against Discord's Terms of Service.

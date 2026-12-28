# Cloud painting

A sky you paint with clouds. Going over the same spot makes a cloud deeper and denser until it rains, and the whole painting changes with the time of day.

## Run it

Open `index.html` in a current version of Chrome, Edge, Firefox or Safari. There is nothing to install or build. It needs WebGL 2, and runs best with hardware acceleration turned on in the browser.

The page loads the Gabarito font from Google Fonts and falls back to a system font without it. If you turn on real weather or search for a city, it also contacts [Open-Meteo](https://open-meteo.com/), sending the city's rough position or your search. Nothing else uses the network.

## What's in it

- **Brushes:** Puff builds billowy cloud, Wisp paints thin streaks, and Clear wipes cloud away.
- **Time of day:** dawn mist, noon billows, sunset streaks and moonlight. Play runs a full day in under a minute.
- **Live:** follows the real sun, moon and, if you turn it on, the weather. It uses the main city of your time zone unless you choose another. Your painting is set aside while real weather is showing, and comes back afterwards.
- **Moon:** pick any of eight phases, or match the real moon.
- **Scenes:** sea with a lighthouse, forest, meadow, and beach with a palm.
- **Rain:** ripples the water, shakes the trees, pits the sand and brings up flowers in the meadow.
- **Wind:** drifts the clouds and moves the trees, grass and waves. Birds speed up with it behind them and slow down flying into it.
- **Visitors:** gulls and flocks by day, shooting stars at night.

Your sky and settings are saved in your browser.

## Keyboard shortcuts

| Key | Action |
|---|---|
| `1` `2` `3` | Puff, Wisp, Clear |
| `[` `]` | Smaller or larger brush |
| `Space` | Play or pause the day |
| `Ctrl`/`Cmd` + `Z` | Undo |
| `H` | Hide or show the controls |

## Windows app

`windows/` wraps the same page in a small Windows program that needs no installing. With [Go](https://go.dev/) installed, run `windows/build.sh` to make `CloudPainting.exe`. It draws with Microsoft Edge WebView2, which comes with Windows 11 and most Windows 10 PCs.

`F11` switches full screen on and off. The painting is kept in `%LocalAppData%\Cloud painting`.

## How it works

Everything is in `index.html`, drawn by three WebGL shaders:

1. `fsCloud` marches rays through the painted cloud volume. It draws a quarter of the cloud pixels each frame.
2. `fsWeave` blends those pixels into the previous cloud picture.
3. `fsScene` draws the sky, ground, weather and visitors, and puts the clouds in place.

To save power, it draws about 30 frames a second, up to 60 while you paint, and lowers detail if the computer struggles.

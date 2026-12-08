# Harbor, a screen skin for TECHO5

A TECHO5 add-on that adds **Harbor** to the Screen skin choices: deep slate water at dusk behind the
screen, cards like wet stone with a brass edge, and pale words that read easily from across a room.
It is listed after the built-in skins, by its name and the add-on's: "Harbor (add-on name)".

It paints its picture once when it starts and hands the skin to the device. Nothing of the add-on runs
while the screen is drawn, it sees nothing on the screen, and it writes nothing to storage. While it
restarts the choice stays, and the screen wears no skin until it is back.

## Make your own skin

This is also the example to copy. `pack` in `main.go` is the skin: its colors, font, cards and the
picture behind them; `water()` paints the picture. The device checks every word color against
everything it can sit on (the ground, the cards, every part of the picture) and refuses a pack that
reads below 4.5:1; `go test` runs the same check. The format and limits are in TECHO5's
[add-on API reference](https://github.com/HuskerMinion/techo5/blob/main/docs/addon-api.md#skins-skin1).
Name your add-on `techo5-skin-<name>`.

Try it without a device with TECHO5's fake daemon, which draws the skin as a Show does:

```
cd techo5/echod
go run ./cmd/techo5-addon-fake -manifest ../../techo5-skin-harbor/addon.json -png /tmp/harbor.png -- ../../techo5-skin-harbor/techo5-skin-harbor
```

## Build

```
./build.sh
```

It builds `bin/techo5-skin-harbor-arm` (every Echo Show) and `bin/techo5-skin-harbor-arm64` (the
boards with a 64-bit kernel), static with no cgo. Each release's files are built by GitHub Actions and
attested; check one with:

```
gh attestation verify techo5-skin-harbor-arm --repo HuskerMinion/techo5-skin-harbor --source-ref refs/tags/<tag>
```

## License

MIT

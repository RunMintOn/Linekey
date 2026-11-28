# Building and testing Linekey

From the source directory on macOS with Go 1.27.3 or newer:

```sh
go test -count=1 ./...
go tool mygo build -skip-dmg
codesign --verify --deep --strict build/darwin-arm64/Linekey.app
```

The tests cover database migrations and the native UI, including offscreen
interaction with the quick panel and manager. To test the packaged app with
hidden windows, use a separate build with the `e2e` tag:

```sh
GOFLAGS=-tags=e2e go tool mygo build -debug -skip-dmg -o build/native-e2e
python3 scripts/native-e2e.py "$PWD/build/native-e2e/darwin-arm64/Linekey.app/Contents/MacOS/Linekey"
```

The integration test writes its own database, logs and screenshots to a
temporary directory. It uses a simulated clipboard and paste target.

The default build uses an ad-hoc signature. If you maintain an existing build,
match its bundle identifier and signing identity when making a replacement so
macOS can recognize it for Accessibility permissions. The preview helper can
take those values explicitly without editing `mygo.json`:

```sh
python3 scripts/build-native-preview.py --help
```

A downloadable public release can be signed with Developer ID and notarized
separately.

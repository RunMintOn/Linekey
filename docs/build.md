# Building and testing Linekey

From the source directory on macOS with Go 1.27.3 or newer:

```sh
go test -count=1 ./...
go tool mygo build -skip-dmg
codesign --verify --deep --strict build/darwin-arm64/Linekey.app
```

The tests cover database migrations and the native UI, including offscreen
interaction with the quick panel and manager. For screenshots or test targeting,
see [MyGo native UI](mygo-native-ui.md#离屏测试uitester) and
[README artwork](../scripts/readme/README.md). To test the packaged app with
hidden windows, use a separate build with the `e2e` tag:

```sh
GOFLAGS=-tags=e2e go tool mygo build -debug -skip-dmg -o build/native-e2e
python3 scripts/native-e2e.py "$PWD/build/native-e2e/darwin-arm64/Linekey.app/Contents/MacOS/Linekey"
```

The integration test writes its own database, logs and screenshots to a
temporary directory. It uses a simulated clipboard and paste target.

## Isolated tests and package checks

- `mygo build` removes a same-name `.app` in its output directory before
  building. Use a fresh `-o` directory for package experiments.
- For a one-off Go test, put the test file outside the worktree and map a
  repository test path to it with `go test -overlay`. For an index-only check,
  export the staged files with `git checkout-index --all --prefix="$tmp/"`,
  then test in that temporary directory.
- Check `CFBundleDisplayName` and `CFBundleIdentifier` in
  `Contents/Info.plist` with `plutil -extract … raw`. To inspect the packaged
  icon, run `iconutil -c iconset` on `Contents/Resources/AppIcon.icns` and
  compare the resulting sizes with the current [icon design](icon-design.md).
- Verify real Accessibility setup, input methods and cross-app insertion
  in an isolated preview build. Get permission before using the visible
  desktop. Notify the user at least three seconds before starting and again
  after finishing.

## Signing and replacement builds

The default build uses an ad-hoc signature. If you maintain an existing build,
match its bundle identifier and signing identity when making a replacement so
macOS can recognize it for Accessibility permissions. The preview helper can
take those values explicitly without editing `mygo.json`. For a replacement,
pass `--tags ''` with `GOFLAGS` unset. For a trial run, keep the default
`preview` tag and its separate profile.

```sh
python3 scripts/build-native-preview.py --help
```

Before replacing an installed copy, run `codesign --verify --deep --strict`
on the new package and compare `codesign -d -r-` on both copies. Quit the
installed copy before starting the replacement. MyGo keys the single-instance
lock by bundle identifier and display name, so a renamed copy can register the
same global shortcut alongside the original.

A downloadable public release can be signed with Developer ID and notarized
separately.

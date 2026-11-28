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

### Replacing the installed build

Use `ditto` to stage the `.app` so its signature survives. Check the staged
copy with `codesign --verify --deep --strict` and compare its executable with
the build output using `cmp`.

Quit only the instance running from the install path. Match
`NSRunningApplication.runningApplications(withBundleIdentifier:)` on
`bundleURL?.resolvingSymlinksInPath()`, then call `terminate()` and wait for
no process. This leaves preview builds and renamed trial copies running.

Move the installed app aside, move the staged copy in, verify it again, then
launch it with `open -g`. Confirm one running app has the install path as its
bundle URL and `isFinishedLaunching`. If any check fails, move the new copy
out, restore the backup, and launch it again. Keep the backup until the user
has used the new build.

Replacing with the same bundle identifier and signing requirement keeps the
existing Accessibility grant. A new ad-hoc hash does not; re-add the current
build in System Settings instead of resetting TCC. An ad-hoc signature's
designated requirement is its cdhash alone, which `codesign -d -r-` prints as
`designated => cdhash H"…"`, so every build is a different app to TCC: an update
always needs its Accessibility entry removed and added again, not only a
replacement.

The November 2026 replacement installed `~/Applications/Linekey.app` this way.
Its backup is `~/Applications/.linekey-replacement.xa5wfW/backup/Linekey.app`.

A downloadable public release can be signed with Developer ID and notarized
separately.

## Publishing a release

Releases attach an ad-hoc signed DMG from `go tool mygo build`. No Developer ID
is configured, so the download is not notarized, macOS blocks the first launch,
and the downloader approves it once in System Settings → Privacy & Security.
Both READMEs describe that step. Every build has a new ad-hoc signature, so an
update also needs its Accessibility grant made again.

```sh
go test -count=1 ./...
go tool mygo build
codesign --verify --deep --strict build/darwin-arm64/Linekey.app
shasum -a 256 build/darwin-arm64/linekey-<version>-arm64.dmg
git tag v<version> && git push origin v<version>
gh release create v<version> --title "Linekey <version>" \
  --notes-file <notes.md> build/darwin-arm64/linekey-<version>-arm64.dmg
```

Put the DMG checksum in the notes, then download the published asset again and
compare `shasum -a 256` with it.

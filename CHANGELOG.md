# Changelog

All notable changes to this project. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Documentation: HTTP API, architecture, configuration, deployment, troubleshooting, contributing guide.

## [1.0.0]

### Added

- `?slot=` URL parameter to claim a screen on load (kiosk mode).
- `?pass=` and `?gap=` URL parameters to tune flight speed and the pause between laps.
- The server logs every LAN URL it can be reached on at startup.
- `build.sh` cross-compiles self-contained binaries for Linux, Windows and macOS (amd64 and arm64).

### Fixed

- Reloading a tab reclaims its screen number instead of finding it still held by the old page.

## [0.2.0]

### Added

- Moon on the last screen.
- Town silhouette along the bottom of every screen.
- Santa's hat blows back in the wind.
- Stardust trail behind the sleigh.
- Controls hide after 4 seconds without input; **Fullscreen** button.

## [0.1.0]

### Added

- Single Go binary serving an embedded page.
- Screen picker: each monitor claims a screen number; numbers held by another device can't be picked.
- Heartbeats every 3 seconds; a screen is freed 15 seconds after its device goes quiet.
- **Change screen** button, and release on tab close.
- Clock sync with the server so every screen agrees on Santa's position.
- Santa's sleigh and three reindeer, led by Rudolph, fly across screens 1..n and loop.

[Unreleased]: https://github.com/DevanshSharmaT-T/Multidisplay-Animation/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/DevanshSharmaT-T/Multidisplay-Animation/compare/v0.2.0...v1.0.0
[0.2.0]: https://github.com/DevanshSharmaT-T/Multidisplay-Animation/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/DevanshSharmaT-T/Multidisplay-Animation/releases/tag/v0.1.0

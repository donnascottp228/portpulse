# Changelog

All notable changes to **portpulse** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com),
and this project adheres to [Semantic Versioning](https://semver.org).

## [0.1.0] - 2026-12-31

### Added
- Initial public release of `portpulse` CLI utility.
- Fast TCP port probing (`-host`, `-port`, `-timeout`) using Go standard `net` package.
- Microsecond-precision connection latency measurement in milliseconds.
- Cross-platform automated CI/CD builds and Windows PowerShell installer (`scripts/install.ps1`).

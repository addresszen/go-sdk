# Changelog

## 0.2.0 (2026-12-11)

### ⚠ BREAKING CHANGES

* `RemoveFirm`, `BiasIP` and `CurrentCarrier` are now `bool`, and `IsPobox` and `IsBusiness` are `*bool` (nil leaves the filter unset, `new(false)` excludes). Replace `"true"` with `true`.

### Features

* Take on/off query parameters as bool

## 0.1.1 (2026-12-04)

### Bug Fixes

* Export the SDK audit spec fixes

## 0.1.0 (2026-11-30)

### Features

* Add the Go SDK

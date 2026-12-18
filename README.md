# Cubism Go

[![License: MIT](https://img.shields.io/badge/License-MIT-brightgreen?style=flat-square)](/LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/aethiopicuschan/cubism-go.svg)](https://pkg.go.dev/github.com/aethiopicuschan/cubism-go)
[![CI](https://github.com/aethiopicuschan/cubism-go/actions/workflows/ci.yaml/badge.svg)](https://github.com/aethiopicuschan/cubism-go/actions/workflows/ci.yaml)

cubism-go is an unofficial Golang implementation of the [Live2D Cubism SDK](https://www.live2d.com/sdk/about/). It leverages [ebitengine/purego](https://github.com/ebitengine/purego), making it easy to use.

## Installation

```bash
go get -u github.com/aethiopicuschan/cubism-go
```

## Requirements

- Go 1.27.1 or later
- Dynamic library for Cubism Core (Cubism Core for Web on js/wasm)
- Live2D model

Core 5.x and 6.x libraries are selected automatically by their version.
Core 6 support covers the existing Core interface; new blend modes and offscreen
composition are not implemented. Models using offscreens return a load error.

## Usage

Sample code is available in the `example` directory. It demonstrates the use of almost all functionalities, so please refer to it alongside the [Go Reference](https://pkg.go.dev/github.com/aethiopicuschan/cubism-go).

Additionally, there is a `renderer/ebitengine` package for rendering implementations.
This package enables seamless integration with projects using [Ebiten](https://ebitengine.org/). Of course, you can also use your custom `renderer`.

Moreover, there are several implementations available for audio playback:

- `sound/normal`
  - A straightforward implementation
- `sound/delay`
  - An implementation that defers loading and decoding of audio files until playback
- `sound/disabled`
  - An implementation that disables audio playback

You can also implement your own version of these.

## WebAssembly

On js/wasm, cubism-go calls Cubism Core for Web (`live2dcubismcore.js` from the
Cubism SDK for Web) instead of a dynamic library. Load it before the Go program
starts, then pass `""` (or the name of its global object, `Live2DCubismCore` by
default) to `NewCubism`.

```html
<script src="live2dcubismcore.min.js"></script>
<script src="wasm_exec.js"></script>
```

There is no OS filesystem in the browser, so load models from an `fs.FS`, such as
an `embed.FS`, with `LoadModelFS`. The `renderer/ebitengine` package loads the
textures from the same `fs.FS`.

```go
c, err := cubism.NewCubism("")
m, err := c.LoadModelFS(models, "Haru/Haru.model3.json")
```

Motion sounds of such models are loaded with `Cubism.LoadSoundFS`. `sound/normal`
and `sound/delay` do not build for js/wasm.

## Development

Renderer tests require a display. On headless Linux, install `xvfb` and `xauth`
alongside the native dependencies listed in `.github/workflows/ci.yaml`, then run
`xvfb-run -a go test ./...`.

For `pre-commit` hooks, we use [lefthook](https://github.com/evilmartians/lefthook). The configured tools include:

- [staticcheck](https://staticcheck.dev)
- [typos](https://github.com/crate-ci/typos)

If you're using [Homebrew](https://brew.sh/), you can install all the necessary tools with the following command:

```sh
brew install lefthook staticcheck typos-cli
```

After that, run `lefthook install` to enable the hooks.

The same checks are also performed using GitHub Actions.

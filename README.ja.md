# Cubism Go

[![License: MIT](https://img.shields.io/badge/License-MIT-brightgreen?style=flat-square)](/LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/aethiopicuschan/cubism-go.svg)](https://pkg.go.dev/github.com/aethiopicuschan/cubism-go)
[![CI](https://github.com/aethiopicuschan/cubism-go/actions/workflows/ci.yaml/badge.svg)](https://github.com/aethiopicuschan/cubism-go/actions/workflows/ci.yaml)

cubism-goは[Live2D Cubism SDK](https://www.live2d.com/sdk/about/)の非公式版のGolang実装です。[ebitengine/purego](https://github.com/ebitengine/purego)を用いているため扱いやすいです。

## インストール

```bash
go get -u github.com/aethiopicuschan/cubism-go
```

## 動作に必要なもの

- Go 1.27.1以降
- cubism coreの動的ライブラリ(js/wasmではCubism Core for Web)
- Live2Dモデル

Core 5.x・6.xはライブラリのバージョンから自動選択されます。
Core 6対応は既存のCoreインターフェースの範囲です。新しいブレンドモードと
オフスクリーン合成は未実装で、オフスクリーンを使用するモデルは読み込み時にエラーを返します。

## 使い方

exampleディレクトリにサンプルコードがあります。おおむね全ての機能を利用したものとなっているので、[Go Reference](https://pkg.go.dev/github.com/aethiopicuschan/cubism-go)と合わせて参照してください。

また、描画の実装として `renderer/ebitengine` パッケージがあります。
これにより、[Ebitegine](https://ebitengine.org/)を用いたプロジェクトで簡単に利用することができます。もちろん、自身で実装した `renderer` を使うことも可能です。

また、音声の再生のための実装をいくつか用意しています。

- `sound/normal`
  - 一番素直と思われる実装
- `sound/delay`
  - 音声ファイルの読み込みやデコード等を再生時まで遅延させる実装
- `sound/disabled`
  - 音声再生を無効化する実装

こちらも自身で実装することが可能です。

## WebAssembly

js/wasmでは、動的ライブラリの代わりにCubism Core for Web(Cubism SDK for Webの
`live2dcubismcore.js`)を呼び出します。Goのプログラムを起動する前に読み込み、
`NewCubism`には`""`(またはグローバルオブジェクトの名前。既定は`Live2DCubismCore`)を渡してください。

```html
<script src="live2dcubismcore.min.js"></script>
<script src="wasm_exec.js"></script>
```

ブラウザにはOSのファイルシステムが無いため、`embed.FS`などの`fs.FS`から`LoadModelFS`で
モデルを読み込んでください。`renderer/ebitengine`パッケージはテクスチャも同じ`fs.FS`から読み込みます。

```go
c, err := cubism.NewCubism("")
m, err := c.LoadModelFS(models, "Haru/Haru.model3.json")
```

このモデルのモーションの音声は`Cubism.LoadSoundFS`で読み込みます。`sound/normal`と
`sound/delay`はjs/wasm向けにはビルドできません。

## 開発時のこと

描画テストにはディスプレイが必要です。ヘッドレスLinux環境では、
`.github/workflows/ci.yaml` に記載されたネイティブ依存関係に加えて
`xvfb` と `xauth` をインストールし、`xvfb-run -a go test ./...` を実行してください。

`pre-commit`フックのために[lefthook](https://github.com/evilmartians/lefthook)を利用しています。内容は以下の通りです。

- [staticcheck](https://staticcheck.dev)
- [typos](https://github.com/crate-ci/typos)

[Homebrew](https://brew.sh/)を利用している場合は以下のコマンドで全てインストールできます。

```sh
brew install lefthook staticcheck typos-cli
```

合わせて`lefthook install`を実行することで、フックが有効になります。

また、GitHub Actionsでも同様のチェックを行っています。

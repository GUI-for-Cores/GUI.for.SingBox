## Preview

Take a look at the live version here: 👉 <a href="https://gui-for-cores.github.io/guide/gfs/" target="_blank">Live Demo</a>

<div align="center">
  <img src="docs/imgs/light.png">
</div>

## Document

[Community](https://gui-for-cores.github.io/guide/gfs/community)

## Build

Use Go as specified in `go.mod`, Node.js and pnpm. On Windows install WebView2. On Linux install GTK 3 and WebKitGTK 4.1 development packages. On macOS use Xcode command line tools.

Run these commands in the project root.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
wails3 build
```

The build installs the locked frontend dependencies, checks TypeScript and writes the application to `build/bin`. Run `wails3 dev` for Vite hot reload. See [build and compatibility notes](build/README.md) for testing and release details.

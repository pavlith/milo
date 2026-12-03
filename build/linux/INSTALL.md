# Install Milo Core on Linux amd64

Milo needs GTK4, WebKitGTK 6.0 and an X11 or Wayland desktop session. On Debian or Ubuntu versions that provide WebKitGTK 6.0, install the `libgtk-4-1` and `libwebkitgtk-6.0-4` runtime packages.

Keep the archive and its checksum in the same directory. With the 0.0.1 files, run:

```sh
sha256sum -c milo-0.0.1-linux-amd64.tar.gz.sha256
tar -xzf milo-0.0.1-linux-amd64.tar.gz
cd milo-0.0.1-linux-amd64
./milo --version
./milo
```

For a per-user installation, copy the binary to a directory on your `PATH`. Optionally register a desktop launcher:

```sh
install -Dm755 milo "$HOME/.local/bin/milo"
install -Dm644 io.github.pavlith.milo.platform.desktop \
    "${XDG_DATA_HOME:-$HOME/.local/share}/applications/io.github.pavlith.milo.platform.desktop"
```

The desktop session must have `$HOME/.local/bin` on its `PATH` for this launcher. To remove Milo, delete the installed binary and launcher. Settings, workspace metadata and extension files remain in the Milo directories under your XDG profile.

Use `GDK_BACKEND=x11 ./milo` or `GDK_BACKEND=wayland ./milo` to select the windowing backend. With `MILO_NATIVE_TITLEBAR=1`, Milo uses system window decorations.

The Extensions dialog accepts explicitly trusted local developer packages. Native backends run with your user account's privileges. API v1 supports single-document sandboxed extension UI and transient singleton editors. Installed packages start disabled on each launch. Uninstalling an extension preserves its data.

# Install Milo Core on Linux amd64

Milo needs GTK4, WebKitGTK 6.0 and an X11 or Wayland desktop session. On Debian or Ubuntu versions that provide WebKitGTK 6.0, install the `libgtk-4-1` and `libwebkitgtk-6.0-4` runtime packages.

## Debian and Ubuntu (recommended)

Download the amd64 Debian package and its checksum into the same directory:

```sh
sha256sum -c milo_0.0.1_amd64.deb.sha256
sudo apt install ./milo_0.0.1_amd64.deb
```

APT resolves runtime dependencies, and the package installs the binary in `/usr/bin/milo`, desktop entry and icons under `/usr/share`, and license notices in `/usr/share/doc/milo`. The package is built on Ubuntu 24.04 in CI; compatibility depends on the target distribution providing the required library versions. Install a newer package to upgrade, or use `sudo apt remove milo` to remove it without deleting user data.

A previous per-user or development launcher with the same desktop ID can shadow the system launcher. Remove only the obsolete user-local desktop entry and binary using the per-user removal commands below if you are switching to the Debian installation.

## Portable archive

Keep the archive and its checksum in the same directory. With the 0.0.1 files, run:

```sh
sha256sum -c milo-0.0.1-linux-amd64.tar.gz.sha256
tar -xzf milo-0.0.1-linux-amd64.tar.gz
cd milo-0.0.1-linux-amd64
./milo --version
./milo
```

For a per-user installation, run from the extracted archive:

```sh
./install.sh
```

The installer copies the executable to `$HOME/.local/bin/milo`, registers the desktop entry in `${XDG_DATA_HOME:-$HOME/.local/share}/applications/`, and installs SVG and PNG icons under `icons/hicolor/scalable/apps/` and `icons/hicolor/256x256/apps/` in the same XDG data directory. No root privileges are needed. Re-running the installer updates the user-local installation; the launcher uses an absolute executable path, so the desktop session does not need `$HOME/.local/bin` on its PATH.

The application ID, desktop filename, icon name and GTK program name are all `io.github.pavlith.milo.platform`. On some desktops the shell may need to refresh before it displays a newly registered icon.

To remove Milo without deleting its settings, workspace or extensions:

```sh
data_home=${XDG_DATA_HOME:-$HOME/.local/share}
case "$data_home" in /*) ;; *) data_home=$HOME/.local/share ;; esac
id=io.github.pavlith.milo.platform
rm -f -- "$HOME/.local/bin/milo" \
    "$data_home/applications/$id.desktop" \
    "$data_home/icons/hicolor/scalable/apps/$id.svg" \
    "$data_home/icons/hicolor/256x256/apps/$id.png"
```

Use `GDK_BACKEND=x11 ./milo` or `GDK_BACKEND=wayland ./milo` to select the windowing backend. With `MILO_NATIVE_TITLEBAR=1`, Milo uses system window decorations.

The Extensions dialog accepts explicitly trusted local developer packages. Native backends run with your user account's privileges. API v1 supports single-document sandboxed extension UI and transient singleton editors. Installed packages start disabled on each launch. Uninstalling an extension preserves its data.

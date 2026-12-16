//go:build linux

package agent

import (
    "context"
    "errors"
    "os"
    "path/filepath"
    "time"

    "golang.org/x/sys/unix"
)

// One lock covers credential load, sign-in, refresh and atomic replacement.
// Refresh-token rotation must not race another desktop process.
func (s *accountStore) lock(ctx context.Context) (func(), error) {
    directory := filepath.Dir(s.path())
    if os.MkdirAll(directory, 0700) != nil { return nil, errAuth }
    info, err := os.Lstat(directory)
    if err != nil || !info.IsDir() || info.Mode().Perm() & 0077 != 0 { return nil, errAuth }
    fd, err := unix.Open(filepath.Join(directory, ".lock"), unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
    if err != nil { return nil, errAuth }
    var stat unix.Stat_t
    if unix.Fstat(fd, &stat) != nil || stat.Mode & unix.S_IFMT != unix.S_IFREG || stat.Mode & 0077 != 0 || stat.Uid != uint32(os.Getuid()) {
        unix.Close(fd)
        return nil, errAuth
    }
    ticker := time.NewTicker(50*time.Millisecond)
    defer ticker.Stop()
    for {
        if err := ctx.Err(); err != nil { unix.Close(fd); return nil, err }
        err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
        if err == nil {
            return func() { _ = unix.Flock(fd, unix.LOCK_UN); _ = unix.Close(fd) }, nil
        }
        if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
            unix.Close(fd)
            return nil, errAuth
        }
        select { case <-ctx.Done(): unix.Close(fd); return nil, ctx.Err(); case <-ticker.C: }
    }
}

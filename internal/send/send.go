// Package send sends files to a device with Taildrop, through the local
// tailscaled.
package send

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"tailscale.com/client/local"
	"tailscale.com/tailcfg"
)

// ErrAccessDenied means tailscaled refused to send files for this user. On
// Linux only root and the operator user may do that.
var ErrAccessDenied = errors.New("tailscale denied file access")

// Progress reports how much has been sent so far.
type Progress struct {
	Sent  int64  `json:"sent"`  // bytes sent, all files together
	Total int64  `json:"total"` // bytes to send, all files together
	File  string `json:"file"`  // name of the file being sent
	Index int    `json:"index"` // 1-based position of that file
	Count int    `json:"count"` // number of files
}

// Pusher is the part of local.Client used to send a file.
type Pusher interface {
	PushFile(ctx context.Context, target tailcfg.StableNodeID, size int64, name string, r io.Reader) error
}

var _ Pusher = (*local.Client)(nil)

// Files sends the files at paths to the device, one after the other, calling
// progress as bytes go out. It stops at the first failure.
func Files(ctx context.Context, p Pusher, device string, paths []string, progress func(Progress)) error {
	var total int64
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		total += info.Size()
	}

	pr := Progress{Total: total, Count: len(paths)}
	for i, path := range paths {
		pr.File = filepath.Base(path)
		pr.Index = i + 1
		progress(pr)
		if err := file(ctx, p, device, path, &pr, progress); err != nil {
			return fmt.Errorf("sending %s: %w", pr.File, err)
		}
	}
	return nil
}

func file(ctx context.Context, p Pusher, device, path string, pr *Progress, progress func(Progress)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}

	r := &counter{r: f, onRead: func(n int) {
		pr.Sent += int64(n)
		progress(*pr)
	}}
	err = p.PushFile(ctx, tailcfg.StableNodeID(device), info.Size(), pr.File, r)
	if err != nil && strings.Contains(err.Error(), "file access denied") {
		return ErrAccessDenied
	}
	return err
}

// counter reports every read from r.
type counter struct {
	r      io.Reader
	onRead func(n int)
}

func (c *counter) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	if n > 0 {
		c.onRead(n)
	}
	return n, err
}

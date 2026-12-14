package media

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type readSeekCloser interface {
	io.ReadSeeker
	io.Closer
}

type storage interface {
	Put(context.Context, string, string, int64, io.ReadSeeker) error
	Open(context.Context, string, int64) (readSeekCloser, error)
	Remove(context.Context, string) error
}

var errInvalidKey = errors.New("invalid media object key")
var errSizeMismatch = errors.New("media object size mismatch")

func validateKey(key string) error {
	if key == "." || !fs.ValidPath(key) || strings.ContainsRune(key, '\\') || !filepath.IsLocal(filepath.FromSlash(key)) {
		return errInvalidKey
	}
	return nil
}

type localStorage struct {
	root string
}

func newLocalStorage(root string) (*localStorage, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0750); err != nil {
		return nil, err
	}
	return &localStorage{root: root}, nil
}

func (s *localStorage) Put(_ context.Context, key, _ string, size int64, body io.ReadSeeker) error {
	if err := validateKey(key); err != nil {
		return err
	}
	target := filepath.Join(s.root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(target), 0750); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(out, io.LimitReader(body, size+1))
	closeErr := out.Close()
	if copyErr == nil && closeErr == nil && written == size {
		return nil
	}
	_ = os.Remove(target)
	if written != size && copyErr == nil {
		return errors.Join(errSizeMismatch, closeErr)
	}
	return errors.Join(copyErr, closeErr)
}

func (s *localStorage) Open(_ context.Context, key string, _ int64) (readSeekCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(s.root, filepath.FromSlash(key)))
}

func (s *localStorage) Remove(_ context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	err := os.Remove(filepath.Join(s.root, filepath.FromSlash(key)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

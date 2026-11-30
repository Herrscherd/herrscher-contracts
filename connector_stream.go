package contracts

import (
	"context"
	"io"
	"sync"
)

// BoundStream returns stream bounded to maxBytes and to ctx. It yields at most
// maxBytes bytes, then fails with [ErrConnectorTooLarge] when stream holds
// more. Once ctx is done it closes stream, which unblocks a Read in progress
// on any stream whose Close does, and every later Read fails with the
// context's error. Close closes stream once, whoever asks first. A plugin uses
// it to honour [OperationCall.MaxBytes] at the source, and
// [ConnectorInstance.Run] applies it to every declared stream whatever the
// plugin did.
func BoundStream(ctx context.Context, stream io.ReadCloser, maxBytes int64) io.ReadCloser {
	bounded := &boundedStream{capped: cappedReader{reader: stream, left: maxBytes}, stream: stream, cause: ctx.Err}
	bounded.stopWatch = context.AfterFunc(ctx, bounded.closeOnce)
	return bounded
}

type boundedStream struct {
	capped    cappedReader
	stream    io.Closer
	cause     func() error
	stopWatch func() bool
	once      sync.Once
	closeErr  error
}

func (b *boundedStream) Read(buffer []byte) (int, error) {
	if err := b.cause(); err != nil {
		return 0, err
	}
	read, err := b.capped.Read(buffer)
	if cause := b.cause(); cause != nil {
		return read, cause
	}
	return read, err
}

func (b *boundedStream) Close() error {
	b.stopWatch()
	b.closeOnce()
	return b.closeErr
}

func (b *boundedStream) closeOnce() {
	b.once.Do(func() { b.closeErr = b.stream.Close() })
}

type cappedReader struct {
	reader io.Reader
	left   int64
}

func (c *cappedReader) Read(buffer []byte) (int, error) {
	if c.left <= 0 {
		var probe [1]byte
		read, err := c.reader.Read(probe[:])
		if read > 0 {
			return 0, ErrConnectorTooLarge
		}
		return 0, err
	}
	if int64(len(buffer)) > c.left {
		buffer = buffer[:c.left]
	}
	read, err := c.reader.Read(buffer)
	c.left -= int64(read)
	return read, err
}

func boundSources(sources map[string]io.Reader, maxBytes int64) map[string]io.Reader {
	if sources == nil {
		return nil
	}
	bounded := make(map[string]io.Reader, len(sources))
	for name, source := range sources {
		bounded[name] = &cappedReader{reader: source, left: maxBytes}
	}
	return bounded
}

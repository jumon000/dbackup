package compress

import (
	"compress/gzip"
	"fmt"
	"io"
)

// GzipWriter wraps a destination writer, compressing everything written
// to it with gzip. Callers must call Close to flush the final gzip footer.
type GzipWriter struct {
	dest io.Writer
	gz   *gzip.Writer
}

func NewGzipWriter(dest io.Writer) *GzipWriter {
	return &GzipWriter{dest: dest, gz: gzip.NewWriter(dest)}
}

func (g *GzipWriter) Write(p []byte) (int, error) { return g.gz.Write(p) }
func (g *GzipWriter) Close() error                { return g.gz.Close() }

// GzipReader wraps a source reader, transparently decompressing gzip data.
type GzipReader struct {
	src io.Reader
	gz  *gzip.Reader
}

func NewGzipReader(src io.Reader) (*GzipReader, error) {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return nil, fmt.Errorf("compress: failed to read gzip header: %w", err)
	}
	return &GzipReader{src: src, gz: gz}, nil
}

func (g *GzipReader) Read(p []byte) (int, error) { return g.gz.Read(p) }
func (g *GzipReader) Close() error               { return g.gz.Close() }

// IsGzip reports whether data begins with the gzip magic number.
func IsGzip(data []byte) bool {
	return len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b
}

package foldertemplate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

// How a `.ft$` file is processed: a size limit rather than reading
// whatever is there, a refusal of what looks binary rather than
// corrupting it, a UTF-8 byte-order mark kept, and one line at a time (a
// token can't span lines).

var (
	// ErrContentTooLarge: a `.ft$` file is over Options.ContentSizeLimit.
	ErrContentTooLarge = errors.New("content-replacement file exceeds size limit")
	// ErrBinaryContent: a `.ft$` file looks binary.
	ErrBinaryContent = errors.New("content-replacement file looks binary (NUL bytes)")
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

const binarySniffLen = 8 << 10

// processContent copies src to dst, replacing tokens line by line.
func processContent(src io.Reader, dst io.Writer, bindings []binding) error {
	// The buffer must hold what Peek is asked for.
	r := bufio.NewReaderSize(src, binarySniffLen)
	w := bufio.NewWriter(dst)

	head, err := r.Peek(binarySniffLen)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return ErrBinaryContent
	}
	if bytes.HasPrefix(head, utf8BOM) {
		if _, err := r.Discard(len(utf8BOM)); err != nil {
			return err
		}
		if _, err := w.Write(utf8BOM); err != nil {
			return err
		}
	}
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			if _, werr := w.WriteString(applyToContent(line, bindings)); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
	}
	return w.Flush()
}

// writeFile makes dstPath from srcPath: tokens replaced when bindings is
// not nil, a plain copy otherwise. It never overwrites.
func writeFile(srcPath, dstPath string, bindings []binding, limit int64) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}
	if bindings != nil && info.Size() > limit {
		return fmt.Errorf("%s (%d bytes > %d): %w", srcPath, info.Size(), limit, ErrContentTooLarge)
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	if bindings != nil {
		err = processContent(in, out, bindings)
	} else {
		_, err = io.Copy(out, in)
	}
	if err != nil {
		out.Close()
		os.Remove(dstPath)
		return fmt.Errorf("%s: %w", srcPath, err)
	}
	return out.Close()
}

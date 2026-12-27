package appui

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alimy/graem/internal/model"
)

const videoRangeAlign = 4 * 1024

type videoStreamServer struct {
	server   *http.Server
	listener net.Listener
	url      string
}

func (a *App) startVideoStream(loc model.MediaLocation, size int64) (*videoStreamServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	stream := &videoStreamServer{
		listener: listener,
		url:      "http://" + listener.Addr().String() + "/stream",
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		start, end, ranged, valid := parseHTTPRange(r.Header.Get("Range"), size)
		if ranged && !valid {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		offset := start - start%videoRangeAlign
		if !ranged {
			start = 0
			end = size - 1
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		if size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
		}
		if ranged {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
			w.WriteHeader(http.StatusPartialContent)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		out := &streamRangeWriter{dst: w, skip: start - offset, left: -1}
		if size > 0 {
			out.left = end - start + 1
		}
		_ = a.service.StreamMedia(r.Context(), loc, offset, out)
	})
	stream.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		_ = stream.server.Serve(listener)
	}()
	return stream, nil
}

func parseHTTPRange(header string, size int64) (start, end int64, ranged, valid bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, 0, false, true
	}
	if !strings.HasPrefix(header, "bytes=") || strings.Contains(header, ",") || size <= 0 {
		return 0, 0, true, false
	}
	spec := strings.TrimSpace(strings.TrimPrefix(header, "bytes="))
	dash := strings.IndexByte(spec, '-')
	if dash < 0 {
		return 0, 0, true, false
	}
	left, right := spec[:dash], spec[dash+1:]
	switch {
	case left == "":
		suffix, err := strconv.ParseInt(right, 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, true, false
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, size - 1, true, true
	case right == "":
		first, err := strconv.ParseInt(left, 10, 64)
		if err != nil || first < 0 || first >= size {
			return 0, 0, true, false
		}
		return first, size - 1, true, true
	default:
		first, err1 := strconv.ParseInt(left, 10, 64)
		last, err2 := strconv.ParseInt(right, 10, 64)
		if err1 != nil || err2 != nil || first < 0 || last < first || first >= size {
			return 0, 0, true, false
		}
		if last >= size {
			last = size - 1
		}
		return first, last, true, true
	}
}

type streamRangeWriter struct {
	dst  io.Writer
	skip int64
	left int64
}

func (w *streamRangeWriter) Write(p []byte) (int, error) {
	total := len(p)
	if w.skip > 0 {
		if int64(len(p)) <= w.skip {
			w.skip -= int64(len(p))
			return total, nil
		}
		p = p[w.skip:]
		w.skip = 0
	}
	if w.left == 0 {
		return total, nil
	}
	if w.left > 0 && int64(len(p)) > w.left {
		p = p[:w.left]
	}
	n, err := w.dst.Write(p)
	if w.left > 0 {
		w.left -= int64(n)
	}
	if err != nil {
		return total - len(p) + n, err
	}
	return total, nil
}

func (s *videoStreamServer) close() {
	if s == nil {
		return
	}
	_ = s.listener.Close()
	_ = s.server.Close()
}

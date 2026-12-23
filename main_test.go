package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	t.Setenv("ADM_DATA_DIR", t.TempDir())
	t.Setenv("ADM_DOWNLOAD_DIR", t.TempDir())
	return newManager()
}

func waitDone(t *testing.T, m *Manager, id string) *Download {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		d := m.byID[id]
		m.mu.Unlock()
		snap := d.snapshot()
		if snap.Status == "completed" {
			return snap
		}
		if snap.Status == "error" {
			t.Fatalf("download error: %s", snap.Error)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("download time par complete nahi hua")
	return nil
}

func TestSegmentedDownload(t *testing.T) {
	data := make([]byte, 5<<20)
	_, _ = rand.Read(data)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "movie.mp4", time.Now(), bytes.NewReader(data))
	}))
	defer srv.Close()

	m := testManager(t)
	d, err := m.add(addRequest{URL: srv.URL + "/movie.mp4", Connections: 8})
	if err != nil {
		t.Fatal(err)
	}
	done := waitDone(t, m, d.ID)
	got, err := os.ReadFile(done.FinalPath)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("downloaded file asal file se match nahi karti")
	}
	if len(done.Segments) < 2 {
		t.Fatalf("segmented download nahi hua, segments=%d", len(done.Segments))
	}
	t.Logf("segmented ok: %d segments, %s", len(done.Segments), humanBytes(int64(len(got))))
}

func TestHLSDownload(t *testing.T) {
	segs := [][]byte{[]byte("SEGMENT-ONE-"), []byte("SEGMENT-TWO-"), []byte("SEGMENT-THREE")}
	mux := http.NewServeMux()
	var base string
	mux.HandleFunc("/master.m3u8", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=800000,RESOLUTION=640x360\n360/index.m3u8\n#EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720\n720/index.m3u8\n")
	})
	mux.HandleFunc("/720/index.m3u8", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "#EXTM3U\n#EXT-X-TARGETDURATION:4\n#EXT-X-MEDIA-SEQUENCE:0\n")
		for i := range segs {
			fmt.Fprintf(w, "#EXTINF:4.0,\nseg%d.ts\n", i)
		}
		fmt.Fprint(w, "#EXT-X-ENDLIST\n")
	})
	mux.HandleFunc("/720/", func(w http.ResponseWriter, r *http.Request) {
		var i int
		_, _ = fmt.Sscanf(filepath.Base(r.URL.Path), "seg%d.ts", &i)
		_, _ = w.Write(segs[i])
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	base = srv.URL
	_ = base

	m := testManager(t)
	d, err := m.add(addRequest{URL: srv.URL + "/master.m3u8", Filename: "myvideo.ts"})
	if err != nil {
		t.Fatal(err)
	}
	done := waitDone(t, m, d.ID)
	got, err := os.ReadFile(done.FinalPath)
	if err != nil {
		t.Fatal(err)
	}
	want := bytes.Join(segs, nil)
	if !bytes.Equal(got, want) {
		t.Fatalf("HLS output ghalat: %q vs %q", got, want)
	}
	t.Logf("hls ok: %s", done.FinalPath)
}

func TestPlaylistParseAndAES(t *testing.T) {
	pl := parsePlaylist("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=100,RESOLUTION=854x480\n480.m3u8\n", "https://x.test/a/master.m3u8")
	if !pl.IsMaster || len(pl.Variants) != 1 || pl.Variants[0].Height != 480 ||
		pl.Variants[0].URL != "https://x.test/a/480.m3u8" {
		t.Fatalf("master parse ghalat: %+v", pl.Variants)
	}
	key := []byte("0123456789abcdef")
	plain := []byte("hello afzalix video!!")
	pad := 16 - len(plain)%16
	padded := append(append([]byte{}, plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, _ := aes.NewCipher(key)
	iv := make([]byte, 16)
	iv[15] = 7
	enc := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(enc, padded)
	dec, err := decryptAES128(enc, key, nil, 7)
	if err != nil || !bytes.Equal(dec, plain) {
		t.Fatalf("AES decrypt ghalat: %q %v", dec, err)
	}
}

func TestSplitSegmentsResumeLayout(t *testing.T) {
	segs := splitSegments(4<<20, 4, nil)
	var total int64
	for _, s := range segs {
		total += s.End - s.Start + 1
	}
	if total != 4<<20 || len(segs) != 4 {
		t.Fatalf("split ghalat: %+v", segs)
	}
	again := splitSegments(4<<20, 8, segs) // saved layout must be reused for resume
	if len(again) != 4 {
		t.Fatal("resume layout reuse nahi hua")
	}
	if !strings.Contains(sanitizeFilename(`a<b>:"c".mp4`), "_") {
		t.Fatal("filename sanitize fail")
	}
}

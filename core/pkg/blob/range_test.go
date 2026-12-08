package blob

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// fakeS3 answers a GET of one object with the range asked for, and a
// listing of two keys; it records each request.
type fakeS3 struct {
	mu   sync.Mutex
	reqs []string
	body string
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.reqs = append(f.reqs, r.Method+" "+r.URL.Path+" "+r.Header.Get("Range")+" "+r.URL.RawQuery)
	f.mu.Unlock()
	if r.URL.Query().Get("list-type") == "2" {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>b</Name><Prefix>p/</Prefix><KeyCount>2</KeyCount>`+
			`<MaxKeys>1000</MaxKeys><IsTruncated>false</IsTruncated>`+
			`<Contents><Key>p/1</Key><Size>3</Size></Contents><Contents><Key>p/2</Key><Size>5</Size></Contents></ListBucketResult>`)
		return
	}
	from, to := 0, len(f.body)-1
	if rg := r.Header.Get("Range"); rg != "" {
		a, b, _ := strings.Cut(strings.TrimPrefix(rg, "bytes="), "-")
		from, _ = strconv.Atoi(a)
		if b != "" {
			to, _ = strconv.Atoi(b)
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, to, len(f.body)))
		w.Header().Set("Content-Length", strconv.Itoa(to-from+1))
		w.Header().Set("ETag", `"e"`)
		w.Header().Set("Last-Modified", "Mon, 07 Dec 2026 10:00:00 GMT")
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.Header().Set("Content-Length", strconv.Itoa(len(f.body)))
		w.Header().Set("ETag", `"e"`)
		w.Header().Set("Last-Modified", "Mon, 07 Dec 2026 10:00:00 GMT")
	}
	_, _ = io.WriteString(w, f.body[from:to+1])
}

func fakeStore(t *testing.T, f *fakeS3) *S3Store {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c, err := minio.New(strings.TrimPrefix(srv.URL, "http://"), &minio.Options{Creds: credentials.NewStaticV4("k", "s", ""), Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	return &S3Store{client: c, bucket: "bkt"}
}

// A ranged read is one GET of just that range: no Stat before it.
func TestGetRangeOneRequest(t *testing.T) {
	f := &fakeS3{body: "0123456789abcdef"}
	s := fakeStore(t, f)
	for _, c := range []struct {
		off, n int64
		want   string
		rng    string
	}{{4, 5, "45678", "bytes=4-8"}, {10, -1, "abcdef", "bytes=10-"}, {0, -1, "0123456789abcdef", ""}} {
		f.mu.Lock()
		f.reqs = nil
		f.mu.Unlock()
		body, err := s.GetRange(context.Background(), "k", c.off, c.n)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(body)
		_ = body.Close()
		if err != nil || string(got) != c.want {
			t.Fatalf("%d+%d: %q %v", c.off, c.n, got, err)
		}
		f.mu.Lock()
		reqs := f.reqs
		f.mu.Unlock()
		if len(reqs) != 1 || !strings.HasPrefix(reqs[0], "GET /bkt/k "+c.rng+" ") {
			t.Fatalf("%d+%d: requests %q", c.off, c.n, reqs)
		}
	}
}

func TestList(t *testing.T) {
	f := &fakeS3{}
	s := fakeStore(t, f)
	got, err := s.List(context.Background(), "p/", "p/0", 0)
	if err != nil || len(got) != 2 || got[0] != (ListedObject{Key: "p/1", Size: 3}) || got[1].Key != "p/2" {
		t.Fatalf("%+v %v", got, err)
	}
	if one, err := s.List(context.Background(), "p/", "", 1); err != nil || len(one) != 1 {
		t.Fatalf("most 1: %+v %v", one, err)
	}
	if !strings.Contains(f.reqs[0], "start-after=p%2F0") {
		t.Fatalf("request %q", f.reqs[0])
	}
}

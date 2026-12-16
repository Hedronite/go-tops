package tn

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"strings"
)

const maxBody = 1 << 20

func LimitReaderDirect(resp *http.Response) {
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	_, _ = b, err
}

func LimitReaderLocal(resp *http.Response) {
	lim := io.LimitReader(resp.Body, maxBody)
	_, _ = io.ReadAll(lim)
}

func MaxBytes(w http.ResponseWriter, req *http.Request) {
	_, _ = io.ReadAll(http.MaxBytesReader(w, req.Body, maxBody))
}

func MaxBytesLocal(w http.ResponseWriter, req *http.Request) {
	lim := http.MaxBytesReader(w, req.Body, maxBody)
	_, _ = io.ReadAll(lim)
}

func LimitedReaderLiteral(r io.Reader) {
	_, _ = io.ReadAll(&io.LimitedReader{R: r, N: maxBody})
}

func BytesReaderManual() {
	_, _ = io.ReadAll(bytes.NewReader([]byte("ok")))
}

func StringsReaderManual() {
	_, _ = io.ReadAll(strings.NewReader("ok"))
}

func CopyNBounded(r io.Reader) {
	var b bytes.Buffer
	_, _ = io.CopyN(&b, r, maxBody)
}

func CopyBoundedSource(r io.Reader) {
	var b bytes.Buffer
	_, _ = io.Copy(&b, io.LimitReader(r, maxBody))
	var s strings.Builder
	_, _ = io.Copy(&s, strings.NewReader("ok"))
	var b2 bytes.Buffer
	_, _ = io.CopyBuffer(&b2, bytes.NewReader([]byte("ok")), make([]byte, 16))
}

func CopyToHash(f io.Reader) {
	h := sha256.New()
	_, _ = io.Copy(h, f)
}

func AckedRead(r io.Reader) {
	_, _ = io.ReadAll(r) //tops:ack G-20 bounded by upstream reverse proxy body limit
}

func AckedReadPrev(r io.Reader) {
	//tops:ack G-20 bounded by upstream reverse proxy body limit
	_, _ = io.ReadAll(r)
}

func AckedCopy(r io.Reader) {
	var b bytes.Buffer
	_, _ = io.Copy(&b, r) //tops:ack G-20 bounded by trusted internal producer contract
}

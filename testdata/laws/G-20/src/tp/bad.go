package tp

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
)

func ReadAllBody(req *http.Request) {
	_, _ = io.ReadAll(req.Body) // want "unbounded io.ReadAll"
}

func ReadAllResp(resp *http.Response) {
	_, _ = io.ReadAll(resp.Body) // want "unbounded io.ReadAll"
}

func ReadAllConn(c net.Conn) {
	_, _ = io.ReadAll(c) // want "unbounded io.ReadAll"
}

func ReadAllStdin() {
	_, _ = io.ReadAll(os.Stdin) // want "unbounded io.ReadAll"
}

func ReadAllAny(r io.Reader) {
	_, _ = io.ReadAll(r) // want "unbounded io.ReadAll"
}

func Reassigned(lim io.Reader, r io.Reader) {
	bound := io.LimitReader(lim, 8)
	bound = r
	_, _ = io.ReadAll(bound) // want "unbounded io.ReadAll"
}

func CopyBuffer(r io.Reader) {
	var b bytes.Buffer
	_, _ = io.Copy(&b, r) // want "unbounded io.Copy"
}

func CopyBuilder(r io.Reader) {
	var b strings.Builder
	_, _ = io.Copy(&b, r) // want "unbounded io.Copy"
}

func CopyBufferCall(r io.Reader) {
	var b bytes.Buffer
	_, _ = io.CopyBuffer(&b, r, make([]byte, 32)) // want "unbounded io.Copy"
}

func AddressBufferSource(r io.Reader) {
	type holder struct{}
	_, _ = io.ReadAll(&bytes.Buffer{}) // want "unbounded io.ReadAll"
	_ = holder{}
}

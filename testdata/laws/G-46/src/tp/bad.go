package tp

import (
	"archive/tar"
	"archive/zip"
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

func badPathValue(r *http.Request) {
	name := r.PathValue("file")
	_, _ = os.Open(filepath.Join("/srv/data", name)) // want "untrusted taint reaches filesystem sink os.Open"
}

func badQuery(r *http.Request) {
	_, _ = os.ReadFile(filepath.Join("/srv/data", r.URL.Query().Get("f"))) // want "untrusted taint reaches filesystem sink os.ReadFile"
}

func badURLPath(r *http.Request) {
	_, _ = os.Open(filepath.Join("/srv", r.URL.Path)) // want "untrusted taint reaches filesystem sink os.Open"
}

func badRawQuery(r *http.Request) {
	_, _ = os.Open(r.URL.RawQuery) // want "untrusted taint reaches filesystem sink os.Open"
}

func badFormValue(r *http.Request) {
	_, _ = os.Stat(filepath.Join("/tmp", r.FormValue("n"))) // want "untrusted taint reaches filesystem sink os.Stat"
}

func badHeader(r *http.Request) {
	_, _ = os.OpenFile(filepath.Join("/srv", r.Header.Get("X-File")), os.O_RDONLY, 0) // want "untrusted taint reaches filesystem sink os.OpenFile"
}

type payload struct{ Name string }

func (p payload) Path() string { return p.Name }

func badDecoded(r *http.Request) {
	var p payload
	_ = json.NewDecoder(r.Body).Decode(&p)
	_, _ = os.Open(filepath.Join("/srv", p.Name)) // want "untrusted taint reaches filesystem sink os.Open"
}

func badDecodedDirect(r *http.Request) {
	var p payload
	_ = json.NewDecoder(r.Body).Decode(&p)
	_, _ = os.Open(p.Name) // want "untrusted taint reaches filesystem sink os.Open"
}

func badDecodedMethod(r *http.Request) {
	var p payload
	_ = json.NewDecoder(r.Body).Decode(&p)
	_, _ = os.Open(filepath.Join("/srv", p.Path())) // want "untrusted taint reaches filesystem sink os.Open"
}

func badUnmarshal(data []byte) {
	var p payload
	_ = json.Unmarshal(data, &p)
	_ = os.Remove(filepath.Join("/srv", p.Name)) // want "untrusted taint reaches filesystem sink os.Remove"
}

func badTar(root string, hdr *tar.Header) {
	_, _ = os.Open(filepath.Join(root, hdr.Name)) // want "untrusted taint reaches filesystem sink os.Open"
}

func badZip(root string, f *zip.File) {
	_ = os.WriteFile(filepath.Join(root, f.Name), nil, 0o644) // want "untrusted taint reaches filesystem sink os.WriteFile"
}

func badJoinUnverified(root, userInput string) {
	_, _ = os.Open(filepath.Join(root, userInput)) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

func badConcatUnverified(root, x string) {
	_, _ = os.Open(root + "/" + x) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

func badPathJoinUnverified(userInput string) {
	_, _ = os.Stat(path.Join("/srv", userInput)) // want "unconfined dynamic path reaches filesystem sink os.Stat"
}

func badJoinViaVariable(root, userInput string) {
	p := filepath.Join(root, "data", userInput)
	_, _ = os.ReadFile(p) // want "unconfined dynamic path reaches filesystem sink os.ReadFile"
}

func badMkdirUnverified(root, sub string) {
	_ = os.MkdirAll(filepath.Join(root, sub), 0o755) // want "unconfined dynamic path reaches filesystem sink os.MkdirAll"
}

func badCleanUnverified(root, sub string) {
	p := filepath.Clean(filepath.Join(root, sub))
	_, _ = os.Open(p) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

func badRenameUnverified(root, newName string) {
	_ = os.Rename(filepath.Join(root, "fixed.txt"), filepath.Join(root, newName)) // want "unconfined dynamic path reaches filesystem sink os.Rename"
}

func badAckShort(root, userInput string) {
	//tops:ack G-46 two words
	_, _ = os.Open(filepath.Join(root, userInput)) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

func badAckWrongLaw(root, userInput string) {
	//tops:ack G-45 three valid words
	_, _ = os.Open(filepath.Join(root, userInput)) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

func badAckFar(root, userInput string) {
	//tops:ack G-46 far away comment with enough words

	_, _ = os.Open(filepath.Join(root, userInput)) // want "unconfined dynamic path reaches filesystem sink os.Open"
}

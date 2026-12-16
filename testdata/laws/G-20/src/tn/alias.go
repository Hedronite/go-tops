package tn

import iolib "io"

func AliasLimitReader(r iolib.Reader) {
	_, _ = iolib.ReadAll(iolib.LimitReader(r, maxBody))
}

func AliasCopyN(r iolib.Reader) {
	var b []byte
	file := &limitedSink{buf: &b}
	_, _ = iolib.CopyN(file, r, maxBody)
}

type limitedSink struct{ buf *[]byte }

func (s *limitedSink) Write(p []byte) (int, error) {
	*s.buf = append(*s.buf, p...)
	return len(p), nil
}

package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func (reader rot13Reader) Read(b []byte) (n int, e error) {

	nb, err := reader.r.Read(b)
	for i := 0; i < len(b); i++ {
		if b[i] == ' ' {
			continue
		}
		if b[i] > 'm' {
			b[i] -= 13
		} else {
			b[i] += 13
		}
	}
	return nb, err
}

type upperReader struct {
	r io.Reader
}

func (reader upperReader) Read(b []byte) (n int, e error) {

	nb, err := reader.r.Read(b)
	for i := 0; i < nb; i++ {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] = b[i] - 'a' + 'A'
		}
	}
	return nb, err
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	io.Copy(os.Stdout, upperReader{rot13Reader{s}})
}

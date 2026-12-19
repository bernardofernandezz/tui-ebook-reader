package comic

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/nwaples/rardecode/v2"
)

// zipSource lê as páginas sob demanda: o zip permite acesso aleatório.
type zipSource struct {
	rc    *zip.ReadCloser
	files map[string]*zip.File
	order []string
}

func openZip(file string) (*zipSource, error) {
	rc, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	s := &zipSource{rc: rc, files: map[string]*zip.File{}}
	for _, f := range rc.File {
		if f.FileInfo().IsDir() {
			continue
		}
		s.files[f.Name] = f
		s.order = append(s.order, f.Name)
	}
	return s, nil
}

func (s *zipSource) names() []string { return s.order }

func (s *zipSource) open(name string) (io.ReadCloser, error) {
	f, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("%s não está no arquivo", name)
	}
	return f.Open()
}

func (s *zipSource) Close() error { return s.rc.Close() }

// rarSource carrega tudo na memória ao abrir: rar é sequencial (e em arquivos
// "solid" cada entrada depende das anteriores), então ler sob demanda
// obrigaria a descompactar desde o início a cada página.
type rarSource struct {
	data  map[string][]byte
	order []string
}

func openRar(file string) (*rarSource, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r, err := rardecode.NewReader(f)
	if err != nil {
		return nil, err
	}

	s := &rarSource{data: map[string][]byte{}}
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return s, nil
		}
		if err != nil {
			return nil, err
		}
		if h.IsDir {
			continue
		}
		data, err := io.ReadAll(r)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", h.Name, err)
		}
		s.data[h.Name] = data
		s.order = append(s.order, h.Name)
	}
}

func (s *rarSource) names() []string { return s.order }

func (s *rarSource) open(name string) (io.ReadCloser, error) {
	data, ok := s.data[name]
	if !ok {
		return nil, fmt.Errorf("%s não está no arquivo", name)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *rarSource) Close() error { return nil }

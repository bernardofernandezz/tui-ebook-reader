// Package core guarda a sessão de leitura: documento, posição, bookmarks e
// tempo lido. Nada aqui conhece terminal.
package core

import (
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
)

// Document é o que a sessão precisa de um livro ou de uma HQ.
type Document interface {
	Key() string // identifica o documento no state.json
	Len() int    // capítulos do livro ou páginas da HQ
}

type Session[D Document] struct {
	doc       D
	state     *store.State
	index     int
	startedAt time.Time
}

// New retoma a posição salva quando ela ainda existe no documento.
func New[D Document](doc D, state *store.State) *Session[D] {
	s := &Session[D]{doc: doc, state: state, startedAt: time.Now()}
	if pos := s.bookState().Position; pos.Chapter >= 0 && pos.Chapter < doc.Len() {
		s.index = pos.Chapter
	}
	return s
}

func (s *Session[D]) bookState() *store.BookState { return s.state.Book(s.doc.Key()) }

func (s *Session[D]) Doc() D { return s.doc }

// Index é o capítulo (livro) ou a página (HQ) atual.
func (s *Session[D]) Index() int { return s.index }

// GoTo devolve false se o índice não existir.
func (s *Session[D]) GoTo(index int) bool {
	if index < 0 || index >= s.doc.Len() {
		return false
	}
	s.index = index
	return true
}

// Position devolve o último ponto gravado.
func (s *Session[D]) Position() store.Position {
	return s.bookState().Position
}

func (s *Session[D]) UpdateProgress(percent int) {
	s.bookState().Position = store.Position{Chapter: s.index, Percent: percent, Total: s.doc.Len()}
}

func (s *Session[D]) ToggleBookmark(percent int, label string) {
	s.bookState().ToggleBookmark(store.Bookmark{Chapter: s.index, Percent: percent, Label: label})
}

func (s *Session[D]) HasBookmark(index int) bool {
	return s.bookState().HasBookmark(index)
}

// Bookmarks devolve em ordem de leitura.
func (s *Session[D]) Bookmarks() []store.Bookmark {
	return s.bookState().SortedBookmarks()
}

func (s *Session[D]) Save() error {
	return s.state.Save()
}

// Close soma o tempo de leitura desde a abertura, marca a leitura como a mais
// recente e grava o estado.
func (s *Session[D]) Close() error {
	b := s.bookState()
	b.Seconds += int(time.Since(s.startedAt).Seconds())
	b.LastRead = time.Now()
	return s.state.Save()
}

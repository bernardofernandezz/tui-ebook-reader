// Package iarchive busca e baixa HQs (CBZ/CBR) do Internet Archive.
package iarchive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/fetch"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/natsort"
)

var BaseURL = "https://archive.org"

// apiClient vale para as consultas; o download não tem prazo total (uma HQ
// pode ter centenas de MB), só para o servidor começar a responder.
var (
	apiClient      = &http.Client{Timeout: 30 * time.Second}
	downloadClient = &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 30 * time.Second,
	}}
)

// comicFormats são os nomes que o Internet Archive dá aos formatos de HQ.
var comicFormats = map[string]bool{"Comic Book ZIP": true, "Comic Book RAR": true}

type Item struct {
	ID      string
	Title   string
	Creator string
	Year    string
	Size    int64 // o item inteiro, em bytes
}

type File struct {
	Name string
	Size int64
}

// comicFilter restringe a busca a itens com pelo menos uma HQ.
const comicFilter = `format:("Comic Book ZIP" OR "Comic Book RAR")`

// Search procura primeiro pelo título e, se nada aparecer, em todos os campos
// (descrição, assunto, série...); byTitle diz qual das duas buscas achou. Os
// resultados vêm dos mais baixados para os menos.
func Search(ctx context.Context, query string) (items []Item, byTitle bool, err error) {
	terms := escapeQuery(query)
	if terms == "" {
		return nil, true, nil
	}
	items, err = search(ctx, fmt.Sprintf("title:(%s) AND %s", terms, comicFilter))
	if err != nil || len(items) > 0 {
		return items, true, err
	}
	items, err = search(ctx, fmt.Sprintf("(%s) AND %s", terms, comicFilter))
	return items, false, err
}

func search(ctx context.Context, q string) ([]Item, error) {
	params := url.Values{
		"q":      {q},
		"fl[]":   {"identifier", "title", "creator", "year", "item_size"},
		"sort[]": {"downloads desc"},
		"rows":   {"100"},
		"output": {"json"},
	}

	var out struct {
		Response struct {
			Docs []struct {
				Identifier string `json:"identifier"`
				Title      text   `json:"title"`
				Creator    text   `json:"creator"`
				Year       text   `json:"year"`
				Size       text   `json:"item_size"`
			} `json:"docs"`
		} `json:"response"`
	}
	if err := getJSON(ctx, BaseURL+"/advancedsearch.php?"+params.Encode(), &out); err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(out.Response.Docs))
	for _, d := range out.Response.Docs {
		title := string(d.Title)
		if title == "" {
			title = d.Identifier
		}
		size, _ := strconv.ParseInt(string(d.Size), 10, 64)
		items = append(items, Item{ID: d.Identifier, Title: title, Creator: string(d.Creator), Year: string(d.Year), Size: size})
	}
	return items, nil
}

// escapeQuery tira da busca o que tem significado na sintaxe do Lucene, para
// que "Batman: Year One" não vire um filtro de campo.
func escapeQuery(query string) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`+-&|!(){}[]^"~*?:\/`, r) {
			return ' '
		}
		return r
	}, query)
	return strings.Join(strings.Fields(clean), " ")
}

// Files lista as HQs de um item em ordem de leitura. Um item pode ter uma
// edição só ou uma coleção inteira.
func Files(ctx context.Context, id string) ([]File, error) {
	var out struct {
		Files []struct {
			Name   string `json:"name"`
			Format string `json:"format"`
			Size   text   `json:"size"`
		} `json:"files"`
	}
	if err := getJSON(ctx, BaseURL+"/metadata/"+url.PathEscape(id), &out); err != nil {
		return nil, err
	}

	var files []File
	for _, f := range out.Files {
		if !comicFormats[f.Format] {
			continue
		}
		size, _ := strconv.ParseInt(string(f.Size), 10, 64)
		files = append(files, File{Name: f.Name, Size: size})
	}
	sort.Slice(files, func(i, j int) bool { return natsort.Less(files[i].Name, files[j].Name) })
	return files, nil
}

// Download baixa o arquivo do item para dest.
func Download(ctx context.Context, id string, f File, dest string, progress fetch.Progress) error {
	return fetch.ToFile(ctx, downloadClient, DownloadURL(id, f.Name), dest, progress)
}

// DownloadURL escapa cada parte do caminho: nomes de arquivo do acervo têm
// espaços, parênteses e às vezes subpastas.
func DownloadURL(id, name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return BaseURL + "/download/" + url.PathEscape(id) + "/" + strings.Join(parts, "/")
}

func getJSON(ctx context.Context, rawURL string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := apiClient.Do(req)
	if err != nil {
		return fmt.Errorf("internet archive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("internet archive: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("internet archive: resposta inválida: %w", err)
	}
	return nil
}

// text aceita os formatos que a API usa para o mesmo campo: texto, número ou
// lista de textos (que vira uma string separada por vírgulas).
type text string

func (t *text) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	switch {
	case bytes.Equal(data, []byte("null")):
		*t = ""
	case len(data) > 0 && data[0] == '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*t = text(strings.TrimSpace(s))
	case len(data) > 0 && data[0] == '[':
		var list []text
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		parts := make([]string, len(list))
		for i, s := range list {
			parts[i] = string(s)
		}
		*t = text(strings.Join(parts, ", "))
	default:
		*t = text(data)
	}
	return nil
}

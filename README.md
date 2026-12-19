# tbook

Um leitor de EPUB e HQs que mora no terminal. Abre o livro, mostra a capa, desenha as imagens em blocos coloridos e retoma a leitura exatamente de onde você parou — sem app pesado, sem janelas, sem distração.

![tbook lendo um EPUB no terminal](assets/image.png)

## A experiência

Você abre o terminal, digita `tbook livro.epub` e o livro está lá. Setas trocam de capítulo, `/` busca um trecho, `b` marca o ponto, `t` troca o tema. Ao sair, o tbook guarda posição, bookmarks e tempo de leitura — na próxima vez, você cai no mesmo parágrafo.

- **Leitura sem distração** — uma coluna centralizada de 40 a 120 colunas (padrão 76), em tema `dark`, `light` ou `sepia`.
- **Capa e ilustrações** — a capa abre a primeira página; as imagens do livro viram arte ANSI (24 bits, com fallback para 256 cores).
- **Busca e bookmarks** — `/` encontra, `n`/`N` pulam entre ocorrências; `b` marca o ponto e `B` leva direto até ele.
- **Memória de leitura** — posição, bookmarks e tempo por livro; `tbook stats` mostra seu histórico.
- **Sua estante no terminal** — `tbook` sozinho abre uma estante de capas, com abas Livros/HQs, busca, ordem por leitura recente e o progresso de cada item; `tbook read harry` abre pelo nome.
- **Clássicos de graça** — `tbook search` e `tbook download` buscam e baixam EPUBs do Project Gutenberg direto para a sua biblioteca.
- **HQs em alta resolução** — `tbook comics` busca no Internet Archive, baixa e abre a HQ (CBZ ou CBR) com a página nítida no Ghostty, kitty e foot.

## Começando em 30 segundos

Sem nenhum livro no computador? Busque um clássico e baixe direto para a estante:

```sh
tbook search "pride and prejudice"
  1342  Pride and Prejudice — Austen, Jane

tbook download 1342
baixando Pride and Prejudice (Austen, Jane)...
salvo em ~/Books/Pride and Prejudice.epub

tbook
```

A estante abre com o livro lá: `enter` lê, e fechar o livro traz você de volta para a estante. Já tem um arquivo? É só apontar:

```sh
tbook livro.epub
```

## A estante

`tbook` (ou `tbook library`) mostra a biblioteca como uma estante: a capa de cada livro e HQ, com título, autor e uma barra de progresso. Embaixo, os detalhes do item selecionado: posição, tempo de leitura e quando foi lido pela última vez. Arquivos sem capa ganham uma capa gerada, com cor própria.

| Tecla                       | Ação                                                   |
| --------------------------- | ------------------------------------------------------ |
| `←↑↓→` ou `h` `j` `k` `l`   | navegar pela grade                                     |
| `enter`                     | ler (ao fechar, volta para a estante)                  |
| `/`                         | buscar por título ou autor, filtrando enquanto digita  |
| `tab`                       | alternar entre Tudo, Livros e HQs                      |
| `s`                         | ordem: recentes, título ou progresso                   |
| `c`                         | buscar e baixar HQs do Internet Archive                |
| `q`                         | sair                                                   |

Metadados e capas ficam em cache (`~/.cache/tbook/shelf`), então a estante abre na hora mesmo com HQs de centenas de MB.

## Durante a leitura

| Tecla                     | Ação                                        |
| ------------------------- | ------------------------------------------- |
| `←` / `→` ou `h` / `l`    | capítulo anterior / próximo                 |
| `c`                       | lista de capítulos                          |
| `j` / `k` ou `↓` / `↑`    | rolar uma linha                             |
| `d` / `u`                 | meia página para baixo / para cima          |
| `espaço` / `pgup`         | página para baixo / para cima               |
| `/`                       | buscar no capítulo                          |
| `n` / `N`                 | próxima / anterior ocorrência da busca      |
| `b`                       | marcar / desmarcar bookmark no ponto atual  |
| `B`                       | abrir a lista de bookmarks                  |
| `t`                       | trocar o tema                               |
| `+` / `-`                 | alargar / estreitar a coluna                |
| `?`                       | ajuda com todos os atalhos                  |
| `q` ou `ctrl+c`           | sair                                        |

Nas listas (capítulos, bookmarks e ajuda): `j`/`k` movem, `enter` abre e `esc` fecha.

## Lendo HQs

```sh
tbook comics spirit
```

Ou aperte `c` na estante. Digite o título, escolha com `j`/`k` e `enter`. A busca procura primeiro nos títulos e, se nada aparecer, em todos os campos (assunto, descrição, série). Cada resultado mostra ano, autor e tamanho. Se o item tiver várias edições, elas aparecem em ordem. A escolhida é baixada para a biblioteca (com barra de progresso, `esc` cancela) e abre na hora; ao fechar, você volta para a estante com ela lá. HQs que você já tem também funcionam: `tbook read minha-hq.cbz`, ou pela estante.

| Tecla                       | Ação                                                  |
| --------------------------- | ----------------------------------------------------- |
| `→` / `l` · `←` / `h`       | próxima / página anterior                             |
| `espaço` · `backspace`      | avança (rola e, no fim, vira) / volta                 |
| `j` / `k`                   | rolar, no ajuste à largura                            |
| `z`                         | alterna o ajuste: página inteira ↔ largura da tela    |
| `:`                         | ir para uma página                                    |
| `g` / `G`                   | primeira / última página                              |
| `q`                         | sair (a página fica salva)                            |

A imagem usa o melhor que o terminal oferece, sem configurar nada:

- **Ghostty e kitty** — protocolo gráfico do kitty, em resolução real.
- **foot, WezTerm, mlterm, iTerm2** — Sixel. No Linux, o tbook também pergunta ao terminal se ele entende Sixel, então o foot funciona mesmo com `term=xterm-256color` no `foot.ini`.
- **Outros (e dentro do tmux)** — blocos coloridos `▀`.

Para forçar um modo, ponha `"graphics": "kitty"`, `"sixel"` ou `"blocks"` no `config.json`. O acervo do Internet Archive é enviado pelos próprios usuários: a disponibilidade e os direitos de cada HQ variam.

### Sua estante

```sh
tbook list                 # lista os livros e HQs da biblioteca
tbook read harry           # abre pelo nome, sem digitar o caminho
tbook toc livro.epub       # capítulos numerados
tbook cat livro.epub -c 3  # imprime o capítulo 3 no stdout
tbook stats                # tempo de leitura por livro
```

A biblioteca é o diretório `library_dir` do config (padrão `~/Books`); `read`, `toc` e `cat` aceitam tanto um caminho quanto um nome de lá.

### Onde ficam os dados

Em `os.UserConfigDir()/tbook` (no Linux, `~/.config/tbook`):

- `config.json` — tema, largura da coluna, `library_dir`, `graphics`, `comic_fit` (ajuste das HQs) e `library_sort` (ordem da estante).
- `state.json` — posição de leitura, bookmarks, segundos lidos e última leitura de cada livro ou HQ.

O cache da estante fica em `os.UserCacheDir()/tbook/shelf` e pode ser apagado sem perder nada.

## Instalação

Binários para Linux e macOS ficam nas releases do GitHub. Com Go 1.27+ também dá para instalar direto:

```sh
go install github.com/bernardofernandezz/tui-ebook-reader/cmd/tbook@latest
```

O binário `tbook` vai para `$(go env GOPATH)/bin` — mantenha essa pasta no `PATH`.

A partir do código:

```sh
git clone https://github.com/bernardofernandezz/tui-ebook-reader
cd tui-ebook-reader
go build -o tbook ./cmd/tbook
```

O tbook lê EPUB 2 e 3 **sem DRM** — arquivos protegidos não abrem — e HQs em CBZ e CBR. O projeto não distribui livros nem HQs: seus arquivos ficam só com você (nada disso é versionado).

## Por baixo do capô

Para quem gosta dos detalhes:

- **Capítulos**: o NCX do livro manda; sem ele, os documentos do spine decidem, ignorando os muito curtos (capa, copyright).
- **Renderização**: Markdown via glamour com temas embutidos em `internal/ui/themes/` (via `go:embed`), com cache por capítulo/largura.
- **Imagens do livro**: cada referência é reduzida (até 48×24) e desenhada com `▀`.
- **Páginas de HQ**: decodificadas e desenhadas fora da goroutine da interface, com a anterior e as duas seguintes já prontas. No kitty/Ghostty a imagem é transmitida uma vez e exibida com placeholders Unicode, que para o Bubble Tea são só texto; no Sixel ela é desenhada na última linha da área, subindo o cursor.
- **Estante**: os metadados chegam em segundo plano, três arquivos por vez, primeiro os que estão na tela; cada capa é desenhada no protocolo do terminal só quando o card aparece. No Sixel, a tela é limpa apenas quando as capas mudam de lugar.
- **Sessão**: `internal/core` guarda capítulo, posição, bookmarks e tempo — sem nada de terminal; a TUI é só uma consumidora.
- **Persistência**: JSON puro, sem banco nem framework.

| Pacote           | Papel                                                                                            |
| ---------------- | ------------------------------------------------------------------------------------------------ |
| `internal/core`  | Sessão de leitura genérica (livro ou HQ): posição, bookmarks e tempo — independente de terminal. |
| `internal/cli`   | Comandos (`read`, `toc`, `cat`, `list`, `library`, `search`, `download`, `comics`, `stats`).     |
| `internal/epub`  | Wrapper do parser `raitucarp/epub`: capítulos via NCX, capa, imagens e limpeza do Markdown.       |
| `internal/comic` | CBZ e CBR: páginas em ordem natural, formato detectado pelo conteúdo, `ComicInfo.xml`.           |
| `internal/iarchive` | Busca e lista as HQs de um item do Internet Archive.                                          |
| `internal/fetch` | Download para a biblioteca via arquivo temporário, com progresso.                                 |
| `internal/natsort` | Ordenação natural ("p2" antes de "p10").                                                        |
| `internal/shelf` | Título, autor, páginas e capa de cada arquivo, com cache em disco para a estante.                 |
| `internal/ui`    | TUI Bubble Tea: estante, leitor de livros e de HQs, busca de HQs e protocolos gráficos.          |
| `internal/store` | Config e estado em JSON (posição, bookmarks, tempo), sem banco nem framework.                     |

## Próximos passos

Posição de leitura que sobrevive à troca de tela, API HTTP local e um leitor no navegador do celular: é para onde o núcleo aponta agora.

## Desenvolvimento

```sh
go run ./cmd/tbook seu-livro.epub   # roda sem gerar binário
go test ./...                       # testes
go vet ./...                        # checagem estática
go build ./...                      # compila todos os pacotes
```

## Feito com

- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) e [Lip Gloss](https://github.com/charmbracelet/lipgloss) — TUI.
- [Glamour](https://github.com/charmbracelet/glamour) — renderização de Markdown no terminal.
- [raitucarp/epub](https://github.com/raitucarp/epub) — parsing de EPUB.
- [Cobra](https://github.com/spf13/cobra) — linha de comando.
- [Gutendex](https://gutendex.com) — catálogo do Project Gutenberg.
- [Internet Archive](https://archive.org) — acervo de HQs.
- [rardecode](https://github.com/nwaples/rardecode) e [go-sixel](https://github.com/mattn/go-sixel) — CBR e Sixel.

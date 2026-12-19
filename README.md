# tbook

**Leitor de EPUB e HQs para o terminal.** Abra seus livros e quadrinhos, veja as capas numa estante, busque e baixe HQs do Internet Archive e retome a leitura exatamente de onde parou, sem sair do terminal.

[![CI](https://github.com/bernardofernandezz/tui-ebook-reader/actions/workflows/ci.yml/badge.svg)](https://github.com/bernardofernandezz/tui-ebook-reader/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/bernardofernandezz/tui-ebook-reader?include_prereleases&sort=semver)](https://github.com/bernardofernandezz/tui-ebook-reader/releases)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

![tbook lendo um EPUB no terminal](assets/image.png)

## Sumário

- [Destaques](#destaques)
- [Instalação](#instalação)
- [Início rápido](#início-rápido)
- [A estante](#a-estante)
- [Lendo livros](#lendo-livros)
- [Lendo HQs](#lendo-hqs)
- [Comandos](#comandos)
- [Terminais suportados](#terminais-suportados)
- [Configuração](#configuração)
- [Dados e cache](#dados-e-cache)
- [Como funciona](#como-funciona)
- [Desenvolvimento](#desenvolvimento)
- [Roteiro](#roteiro)
- [Créditos](#créditos)

## Destaques

- **Leitura sem distração.** Uma coluna centralizada de 40 a 120 colunas, com os temas `dark`, `light` e `sepia`.
- **Estante de capas.** `tbook` sem argumentos mostra sua biblioteca em grade, com abas Livros e HQs, busca ao vivo e ordenação por leitura recente.
- **Memória de leitura.** Posição, bookmarks e tempo de leitura por livro. Ao sair, você volta exatamente ao ponto.
- **HQs em alta resolução.** CBZ e CBR com as páginas nítidas: protocolo gráfico do kitty no Ghostty e no kitty, Sixel no foot, WezTerm e iTerm2, e meio-blocos nos demais.
- **Dois acervos com um comando.** Clássicos do Project Gutenberg (`tbook download`) e HQs do Internet Archive (`tbook comics`), baixados direto para a biblioteca.
- **Instalação e atualização simples.** Um comando para instalar com verificação de checksum e `tbook update` para atualizar.
- **Sem dependências externas.** Um único binário, sem banco de dados nem serviços em segundo plano. Os dados são JSON.

## Instalação

### Linux e macOS

```sh
curl -fsSL https://raw.githubusercontent.com/bernardofernandezz/tui-ebook-reader/main/install.sh | sh
```

O script detecta seu sistema e arquitetura (Linux ou macOS, amd64 ou arm64), baixa a última release, confere o sha256 e instala o `tbook` em `~/.local/bin`. Para outro diretório, defina `TBOOK_BIN_DIR`. Para uma versão específica, defina `TBOOK_VERSION`:

```sh
TBOOK_VERSION=v0.1.0 TBOOK_BIN_DIR=/usr/local/bin sh install.sh
```

### Com Go

Com Go 1.27 ou mais recente:

```sh
go install github.com/bernardofernandezz/tui-ebook-reader/cmd/tbook@latest
```

O binário vai para `$(go env GOPATH)/bin`, que precisa estar no `PATH`.

### A partir do código

```sh
git clone https://github.com/bernardofernandezz/tui-ebook-reader
cd tui-ebook-reader
go build -o tbook ./cmd/tbook
```

### Atualizando

```sh
tbook update          # instala a versão mais recente
tbook update --check  # só avisa se há uma versão nova
```

A atualização baixa a release do GitHub, confere o checksum e troca o binário de forma atômica: se algo falhar no meio, o `tbook` atual continua funcionando. Quem instalou com `go install` ou a partir do código deve atualizar pelo mesmo caminho.

## Início rápido

Sem nenhum livro no computador? Busque um clássico e baixe para a biblioteca:

```sh
tbook search "pride and prejudice"
  1342  Pride and Prejudice — Austen, Jane

tbook download 1342
baixando Pride and Prejudice (Austen, Jane)...
salvo em ~/Books/Pride and Prejudice.epub

tbook
```

Ou leia um arquivo qualquer, pelo caminho ou pelo nome dentro da biblioteca:

```sh
tbook livro.epub
tbook read harry
```

A biblioteca é a pasta `~/Books`, a menos que você mude `library_dir` no [config](#configuração).

## A estante

`tbook` (ou `tbook library`) mostra a biblioteca como uma estante: capa, título, autor e progresso de cada item. Embaixo, os detalhes do item selecionado: posição, tempo de leitura e quando foi lido pela última vez. Arquivos sem capa ganham uma capa gerada, com uma cor derivada do título.

| Tecla                     | Ação                                                  |
| ------------------------- | ----------------------------------------------------- |
| `←` `↑` `↓` `→` ou `h` `j` `k` `l` | navegar pela grade                           |
| `enter`                   | ler (ao fechar, você volta para a estante)            |
| `/`                       | buscar por título ou autor, filtrando enquanto digita |
| `tab` / `shift+tab`       | alternar entre Tudo, Livros e HQs                     |
| `s`                       | mudar a ordem: recentes, título ou progresso          |
| `c`                       | buscar e baixar HQs do Internet Archive               |
| `esc`                     | limpar a busca (ou sair, sem busca ativa)             |
| `q`                       | sair                                                  |

Metadados e capas ficam em cache, então a estante abre na hora mesmo com HQs de centenas de megabytes.

## Lendo livros

Formatos: EPUB 2 e 3 **sem DRM**. Arquivos protegidos não abrem.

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

Formatos: CBZ e CBR (o formato é detectado pelo conteúdo, não pela extensão). Os metadados vêm do `ComicInfo.xml` quando o arquivo tem um.

| Tecla                       | Ação                                                  |
| --------------------------- | ----------------------------------------------------- |
| `→` / `l` · `←` / `h`       | próxima / página anterior                             |
| `espaço` · `backspace`      | avança (rola e, no fim, vira) / volta                 |
| `j` / `k`                   | rolar, no ajuste à largura                            |
| `z`                         | alterna o ajuste: página inteira ↔ largura da tela    |
| `:`                         | ir para uma página                                    |
| `g` / `G`                   | primeira / última página                              |
| `q`                         | sair (a página fica salva)                            |

Para baixar HQs, use `tbook comics spirit` ou `c` na estante. Digite o título, escolha o item com `j`/`k` e `enter`. Se o item tiver várias edições, elas aparecem em ordem. A escolhida é baixada para a biblioteca, com barra de progresso (`esc` cancela), e abre na hora.

A busca procura primeiro nos títulos. Se nada aparecer, procura em todos os campos (assunto, descrição, série) e avisa que os resultados vêm de outros campos. Use o título original em inglês quando puder: é assim que a maioria das HQs está catalogada no Internet Archive.

## Comandos

| Comando                     | O que faz                                                         |
| --------------------------- | ----------------------------------------------------------------- |
| `tbook`                     | abre a estante                                                    |
| `tbook <arquivo\|nome>`     | abre um livro ou uma HQ direto                                    |
| `tbook read <arquivo\|nome>`| o mesmo, com o nome explícito                                     |
| `tbook library`             | abre a estante (igual a `tbook`)                                  |
| `tbook list`               | lista os livros e HQs da biblioteca                                |
| `tbook toc <livro>`         | lista os capítulos numerados                                      |
| `tbook cat <livro> -c 3`    | imprime o capítulo 3 no stdout                                    |
| `tbook search <termo>`      | busca livros no Project Gutenberg                                 |
| `tbook download <id>`       | baixa um EPUB do Project Gutenberg para a biblioteca              |
| `tbook comics [título]`     | busca, baixa e lê HQs do Internet Archive                         |
| `tbook stats`               | tempo de leitura por livro                                        |
| `tbook update [--check]`    | atualiza o tbook para a última versão                             |
| `tbook --version`           | mostra a versão instalada                                         |

## Terminais suportados

A imagem usa o melhor protocolo que o terminal oferece, sem precisar configurar nada:

| Terminal                       | Protocolo      | Observação                                              |
| ------------------------------ | -------------- | ------------------------------------------------------- |
| Ghostty, kitty                 | kitty          | resolução real                                          |
| foot, WezTerm, mlterm, iTerm2  | Sixel          | no Linux, o tbook pergunta ao terminal se ele suporta   |
| Outros                         | meios-blocos   | cores ANSI com `▀`, funciona em qualquer terminal       |
| tmux                           | meios-blocos   | o tmux não repassa os protocolos gráficos               |

Para forçar um modo, use `"graphics": "kitty"`, `"sixel"` ou `"blocks"` no [config](#configuração).

## Configuração

As preferências ficam em `config.json` (no Linux, `~/.config/tbook/config.json`). Todos os campos são opcionais.

| Campo          | Padrão      | Valores                              | Descrição                                       |
| -------------- | ----------- | ------------------------------------ | ----------------------------------------------- |
| `theme`        | `"dark"`    | `dark`, `light`, `sepia`             | tema de leitura                                 |
| `width`        | `76`        | 40 a 120                             | largura da coluna de texto                      |
| `library_dir`  | `~/Books`   | caminho                              | pasta da biblioteca                             |
| `graphics`     | `"auto"`    | `auto`, `kitty`, `sixel`, `blocks`   | protocolo das imagens                           |
| `comic_fit`    | `"page"`    | `page`, `width`                      | ajuste das HQs: página inteira ou largura       |
| `library_sort` | `"recentes"`| `recentes`, `título`, `progresso`    | ordem da estante (muda com `s`)                 |

Exemplo:

```json
{
  "theme": "sepia",
  "width": 72,
  "library_dir": "/home/voce/Quadrinhos",
  "graphics": "auto",
  "comic_fit": "width"
}
```

## Dados e cache

| O que                 | Onde (Linux)                         | Observação                                         |
| --------------------- | ------------------------------------ | -------------------------------------------------- |
| configuração          | `~/.config/tbook/config.json`        | preferências do usuário                            |
| estado de leitura     | `~/.config/tbook/state.json`         | posição, bookmarks, tempo e última leitura         |
| cache da estante      | `~/.cache/tbook/shelf/`              | títulos, autores e capas; pode ser apagado         |

No macOS, a configuração fica em `~/Library/Application Support/tbook`. O cache da estante é reconstruído automaticamente quando um arquivo muda.

## Como funciona

- **Capítulos.** O NCX do livro manda na estrutura. Sem ele, os documentos do spine decidem, ignorando os muito curtos (capa, página de direitos).
- **Renderização de texto.** Markdown via [Glamour](https://github.com/charmbracelet/glamour), com temas embutidos no binário (`go:embed`) e cache por capítulo e largura.
- **Páginas de HQ.** Decodificadas e desenhadas fora da goroutine da interface, com a página anterior e as duas seguintes já prontas: virar a página não espera nada.
- **Protocolo gráfico.** No kitty e no Ghostty, a imagem é transmitida uma vez e exibida com placeholders Unicode, que para o Bubble Tea são só texto. No Sixel, ela é desenhada na última linha da área, depois que o texto é escrito.
- **Sessão independente da tela.** `internal/core` guarda capítulo, posição, bookmarks e tempo. A TUI é só uma consumidora, então a mesma sessão serve para livros e HQs.
- **Persistência.** JSON puro, gravado ao sair e ao trocar de página ou capítulo.

| Pacote              | Papel                                                                                   |
| ------------------- | --------------------------------------------------------------------------------------- |
| `internal/core`     | sessão de leitura genérica (livro ou HQ): posição, bookmarks e tempo                    |
| `internal/cli`      | comandos de linha de comando (cobra)                                                    |
| `internal/epub`     | wrapper do parser `raitucarp/epub`: capítulos via NCX, capa, imagens, Markdown          |
| `internal/comic`    | CBZ e CBR: páginas em ordem natural, formato pelo conteúdo, `ComicInfo.xml`             |
| `internal/shelf`    | título, autor, páginas e capa de cada arquivo, com cache em disco                       |
| `internal/iarchive` | busca e lista as HQs de um item do Internet Archive                                     |
| `internal/fetch`    | download para a biblioteca via arquivo temporário, com progresso                        |
| `internal/update`   | consulta a última release, confere o checksum e troca o binário                         |
| `internal/natsort`  | ordenação natural ("p2" antes de "p10")                                                 |
| `internal/store`    | configuração e estado em JSON                                                           |
| `internal/ui`       | TUI Bubble Tea: estante, leitores, busca de HQs e protocolos gráficos                   |

## Desenvolvimento

Pré-requisitos: Go 1.27 ou mais recente.

```sh
go run ./cmd/tbook seu-livro.epub   # roda sem gerar o binário
go test ./...                       # testes
go test -race ./...                 # testes com detector de corrida
go vet ./...                        # checagem estática
gofmt -l .                          # deve sair vazio
```

Antes de abrir um PR, rode os quatro. O CI roda as mesmas checagens em cada push e PR.

### Releases

Uma tag `v*` dispara o [GoReleaser](https://goreleaser.com) pelo workflow `release`. Ele gera um `tar.gz` por plataforma (Linux e macOS, amd64 e arm64) e um `checksums.txt`. O `install.sh` e o `tbook update` dependem desses nomes de arquivo, então mudar o formato do pacote exige mudar os dois.

```sh
git tag v0.1.0
git push origin v0.1.0
```

### Estrutura do repositório

```
cmd/tbook/          ponto de entrada
internal/           pacotes privados (ver tabela acima)
assets/             imagens do README
install.sh          instalador via curl
.goreleaser.yml     configuração das releases
```

## Roteiro

- Posição de leitura que sobrevive à troca de tela.
- API HTTP local, para ler no navegador do celular.
- Mais fontes de acervo além do Project Gutenberg e do Internet Archive.

Contribuições são bem-vindas: abra uma issue para discutir antes de um PR grande.

## Aviso sobre o conteúdo

O tbook não distribui livros nem HQs. Os arquivos da sua biblioteca ficam só com você (a pasta de dados não é versionada). Os acervos consultados pelo `download` e pelo `comics` são públicos e mantidos por terceiros: a disponibilidade e os direitos de cada item variam. Baixe apenas o que você tem direito de ler.

## Créditos

- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), [Lip Gloss](https://github.com/charmbracelet/lipgloss) e [Glamour](https://github.com/charmbracelet/glamour): a interface e o Markdown no terminal.
- [raitucarp/epub](https://github.com/raitucarp/epub): leitura de EPUB.
- [Cobra](https://github.com/spf13/cobra): linha de comando.
- [rardecode](https://github.com/nwaples/rardecode) e [go-sixel](https://github.com/mattn/go-sixel): CBR e Sixel.
- [Gutendex](https://gutendex.com): catálogo do Project Gutenberg.
- [Internet Archive](https://archive.org): acervo de HQs.

## Licença

Distribuído sob a [licença MIT](LICENSE).

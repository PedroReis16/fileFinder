# FileFinder

Aplicação em Go para o console com **seleção de arquivos por fuzzy filter** (estilo fzf) e **navegação livre** pelo sistema de arquivos.

## Funcionalidades

- **Navegação livre**: escolha qualquer arquivo do computador — comece no diretório atual (ou em um caminho que passar) e navegue com **..** (subir), **~** (Home) ou **/** (raiz)
- **Fuzzy find**: digite para filtrar itens do diretório atual em tempo real
- **Preview**: janela de pré-visualização com caminho e tamanho do item
- **Seleção múltipla** (`-m`): lista recursiva a partir de um diretório e marque vários itens com Tab

## Uso

```bash
# Navegar livremente (começa no diretório atual)
./filefinder

# Começar em um diretório específico (ex.: Home ou outra pasta)
./filefinder ~
./filefinder /caminho/para/pasta

# Seleção múltipla: lista recursiva e marca vários com Tab
./filefinder -m
./filefinder -m /caminho/para/pasta
```

No modo padrão você vê só o conteúdo do diretório atual. Selecione uma pasta para entrar nela, **..** para subir, **~** para ir ao Home ou **/** para ir à raiz. Ao selecionar um **arquivo**, o caminho completo é impresso e o programa encerra.

O caminho do(s) arquivo(s) selecionado(s) é impresso na saída padrão (um por linha em modo múltiplo), ideal para uso em pipelines:

```bash
arquivo=$(./filefinder)
cat "$arquivo"
```

## Teclas (fuzzy finder)

- **Digite**: filtrar
- **↑ / ↓** ou **Tab**: navegar pela lista (como no terminal — Tab avança para o próximo item)
- **Ctrl+C / Esc**: cancelar
- **Enter**: confirmar seleção (ou entrar na pasta)
- **Tab** (com `-m`): marcar/desmarcar item na seleção múltipla

## Requisitos

- Go 1.21+
- Terminal com suporte a TUI (não use em ambientes sem terminal interativo)

## Build

O build usa o código em `vendor/` para que **Tab** navegue na lista no modo normal. Use:

```bash
go build -mod=vendor -o filefinder .
```

## Licença

MIT

# FileFinder

Aplicação em Go para o console com **seleção de arquivos por fuzzy filter** (estilo fzf) e **navegação livre** pelo sistema de arquivos.

## Funcionalidades

- **Navegação por pastas** (padrão): abra pasta por pasta com **..**, **~** e **/**; ao escolher um arquivo, o caminho é impresso.
- **Busca livre** (`-m`): uma única lista com **todos** os arquivos e pastas sob um diretório (por padrão o seu Home). **Digite** para filtrar em tempo real — nome de pasta, arquivo ou parte do caminho — e **Tab** para marcar vários. Nada de “entrar” em pastas: tudo na mesma pesquisa.
- **Preview**: janela de pré-visualização com caminho e tamanho.

## Uso

```bash
# Navegar pasta a pasta (modo padrão)
./filefinder
./filefinder ~
./filefinder /caminho/para/pasta

# Busca livre: pesquisar em todo o Home (digite para filtrar, Tab para multi-seleção)
./filefinder -m

# Busca livre a partir de outro diretório (ex.: disco inteiro ou uma pasta)
./filefinder -m /
./filefinder -m ~/Projetos

# Otimização: limitar profundidade e número de itens (evita travar o terminal)
./filefinder -m -depth 5 -max 50000
# Incluir pastas normalmente ignoradas (ex.: .git, node_modules)
./filefinder -m -no-skip
```

No modo **busca livre** (`-m`), a aplicação lista recursivamente a partir do diretório informado (ou do seu **Home** se não passar nenhum). Você pode digitar qualquer texto para filtrar — nome de pasta, arquivo ou trecho do caminho — e usar **Tab** para marcar vários itens. **Enter** confirma e imprime os caminhos selecionados. A aplicação só termina quando você pressiona Enter (confirmar) ou Esc (cancelar); digitar não encerra.

### Otimização no modo `-m` (estilo [fzf](https://github.com/junegunn/fzf))

Para evitar lentidão e falhas ao exibir muitas sugestões:

- **Pastas ignoradas por padrão**: `.git`, `node_modules`, `vendor`, `__pycache__`, `.cache`, `dist`, `build`, `target`, etc. Use `-no-skip` para não ignorá-las.
- **`-depth N`**: limita a profundidade da varredura (0 = ilimitado). Ex.: `-depth 5` para não descer mais que 5 níveis.
- **`-max N`**: número máximo de itens na lista (padrão 200000). Ao atingir o limite, a lista é truncada e o cabeçalho avisa.
- **Carregamento**: aparece “Carregando listagem...” enquanto a árvore é indexada; o cabeçalho do finder mostra a quantidade de itens (e “lista truncada” se aplicável).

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

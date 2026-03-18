package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ktr0731/go-fuzzyfinder"
)

// errStopWalk interrompe o filepath.Walk ao atingir o limite de entradas.
var errStopWalk = errors.New("stop")

// Pastas ignoradas na indexação (estilo fzf/fd) para evitar listas enormes e lentidão.
// Ver: https://github.com/junegunn/fzf
var defaultSkipDirs = map[string]bool{
	".git": true, ".svn": true, ".hg": true,
	"node_modules": true, "vendor": true, "__pycache__": true,
	".cache": true, ".npm": true, ".yarn": true, ".trash": true,
	"dist": true, "build": true, ".next": true, ".nuxt": true,
	"target": true, ".deps": true, "tmp": true, "temp": true,
}

// Ação especial de navegação (subir, ir para home ou raiz)
const (
	actionParent = ".."
	actionHome   = "home"
	actionRoot   = "root"
)

func main() {
	if err := run(); err != nil {
		if err == fuzzyfinder.ErrAbort {
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}

// searchOpts contém opções de indexação para o modo busca livre (-m).
type searchOpts struct {
	maxDepth   int  // 0 = sem limite
	maxEntries int  // 0 = sem limite
	noSkip     bool // true = não pular pastas padrão (.git, node_modules, etc.)
}

func run() error {
	multi := flag.Bool("m", false, "busca livre: pesquisar em todos os arquivos/pastas (Tab para multi-seleção)")
	depth := flag.Int("depth", 0, "em -m: limite de profundidade (0=ilimitado)")
	max := flag.Int("max", 200000, "em -m: número máximo de itens na lista (evita travar o terminal)")
	noSkip := flag.Bool("no-skip", false, "em -m: não pular pastas como .git e node_modules")
	flag.Parse()
	args := flag.Args()

	// Modo busca livre (-m): sem caminho = pesquisar a partir do Home
	root := "."
	if *multi && len(args) == 0 {
		if h, err := os.UserHomeDir(); err == nil && h != "" {
			root = h
		}
	} else if len(args) > 0 {
		root = args[0]
	}

	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("caminho inválido: %w", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("acesso ao diretório: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("não é um diretório: %s", root)
	}

	if *multi {
		return runSearch(root, searchOpts{
			maxDepth:   *depth,
			maxEntries: *max,
			noSkip:     *noSkip,
		})
	}
	return runNavigate(root)
}

// runNavigate permite navegar livremente pelo sistema de arquivos até escolher um arquivo.
func runNavigate(root string) error {
	homeDir, _ := os.UserHomeDir()
	for {
		entries, err := listDir(root, homeDir)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return fmt.Errorf("diretório vazio: %s", root)
		}

		opts := []fuzzyfinder.Option{
			fuzzyfinder.WithPreviewWindow(func(i, w, h int) string {
				return entries[i].Preview(root)
			}),
			fuzzyfinder.WithHeader(fmt.Sprintf(" %s (↑↓/Tab=navegar | Enter=abrir/confirmar) ", root)),
		}

		idx, err := fuzzyfinder.Find(
			entries,
			func(i int) string { return entries[i].Label },
			opts...,
		)
		if err != nil {
			return err
		}

		e := entries[idx]
		if e.Special != "" {
			switch e.Special {
			case actionParent:
				root = filepath.Dir(root)
			case actionHome:
				root = homeDir
			case actionRoot:
				root = "/"
			}
			continue
		}
		if e.IsDir {
			root = e.Path
			continue
		}
		fmt.Println(e.Path)
		return nil
	}
}

// runSearch: lista recursiva a partir de root e permite pesquisar livremente
// (digitar para filtrar) e selecionar vários com Tab. Otimizado com skip de pastas e limites.
func runSearch(root string, opts searchOpts) error {
	fmt.Fprint(os.Stderr, "Carregando listagem...\r")
	entries, truncated, err := listFilesWithOptions(root, opts)
	fmt.Fprint(os.Stderr, "                    \r") // limpa a linha de carregamento
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("nenhum arquivo ou pasta encontrado em %s", root)
	}

	header := fmt.Sprintf(" %s — %d itens", root, len(entries))
	if truncated {
		header += " (lista truncada; use -max para aumentar)"
	}
	header += " — digite para filtrar | Tab=selecionar | Enter=confirmar "

	finderOpts := []fuzzyfinder.Option{
		fuzzyfinder.WithPreviewWindow(func(i, w, h int) string {
			return entries[i].Preview(root)
		}),
		fuzzyfinder.WithHeader(header),
	}

	idxs, err := fuzzyfinder.FindMulti(
		entries,
		func(i int) string { return entries[i].Label },
		finderOpts...,
	)
	if err != nil {
		return err
	}
	for _, idx := range idxs {
		fmt.Println(entries[idx].Path)
	}
	return nil
}

type fileEntry struct {
	Path   string
	Label  string
	IsDir  bool
	Info   os.FileInfo
	Special string // "..", "home", "root" para ações de navegação
}

func (e fileEntry) Preview(root string) string {
	if e.Special != "" {
		switch e.Special {
		case actionParent:
			return "Voltar ao diretório anterior"
		case actionHome:
			return "Ir para o diretório inicial do usuário"
		case actionRoot:
			return "Ir para a raiz do sistema de arquivos (/)"
		}
	}
	rel, _ := filepath.Rel(root, e.Path)
	if e.IsDir {
		return fmt.Sprintf("Diretório: %s\nCaminho: %s", e.Label, rel)
	}
	return fmt.Sprintf("Arquivo: %s\nCaminho: %s\nTamanho: %d bytes",
		e.Label, rel, e.Info.Size())
}

// listDir lista apenas o conteúdo direto do diretório (um nível) e adiciona
// entradas especiais para navegação (.., Home, Raiz).
func listDir(root, homeDir string) ([]fileEntry, error) {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("ler diretório: %w", err)
	}

	var entries []fileEntry

	// Entradas especiais no topo
	if root != "/" {
		entries = append(entries, fileEntry{
			Label:   ".. (diretório anterior)",
			Path:    filepath.Dir(root),
			Special: actionParent,
			IsDir:   true,
		})
	}
	if homeDir != "" && root != homeDir {
		entries = append(entries, fileEntry{
			Label:   "~ (início / Home)",
			Path:    homeDir,
			Special: actionHome,
			IsDir:   true,
		})
	}
	if root != "/" {
		entries = append(entries, fileEntry{
			Label:   "/ (raiz do sistema)",
			Path:    "/",
			Special: actionRoot,
			IsDir:   true,
		})
	}

	for _, d := range dirs {
		info, err := d.Info()
		if err != nil {
			continue
		}
		name := d.Name()
		if name == "." || name == ".." {
			continue
		}
		path := filepath.Join(root, name)
		label := name
		if d.IsDir() {
			label = name + "/"
		}
		entries = append(entries, fileEntry{
			Path:  path,
			Label: label,
			IsDir: d.IsDir(),
			Info:  info,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		// Especiais sempre primeiro
		if entries[j].Special != "" && entries[i].Special == "" {
			return false
		}
		if entries[i].Special != "" && entries[j].Special == "" {
			return true
		}
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Label < entries[j].Label
	})
	return entries, nil
}

// listFilesWithOptions faz a varredura recursiva com limites e skip de pastas (estilo fzf).
// Retorna (entries, truncated, error).
func listFilesWithOptions(root string, opts searchOpts) ([]fileEntry, bool, error) {
	var entries []fileEntry
	truncated := false
	root = filepath.Clean(root)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsPermission(err) {
				return nil
			}
			return err
		}
		base := filepath.Base(path)
		if base == "." || base == ".." {
			return nil
		}

		rel, errRel := filepath.Rel(root, path)
		if errRel != nil {
			return nil
		}
		// Profundidade: número de segmentos no caminho relativo
		depth := 1 + strings.Count(rel, string(filepath.Separator))
		if opts.maxDepth > 0 && depth > opts.maxDepth {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() && !opts.noSkip && defaultSkipDirs[base] {
			return filepath.SkipDir
		}

		if opts.maxEntries > 0 && len(entries) >= opts.maxEntries {
			truncated = true
			return errStopWalk
		}

		label := rel
		if info.IsDir() {
			label = rel + "/"
		}
		entries = append(entries, fileEntry{
			Path:  path,
			Label: label,
			IsDir: info.IsDir(),
			Info:  info,
		})
		return nil
	})
	if err != nil && err != errStopWalk {
		return nil, false, fmt.Errorf("listar arquivos: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Label < entries[j].Label
	})
	return entries, truncated, nil
}

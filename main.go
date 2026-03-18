package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/ktr0731/go-fuzzyfinder"
)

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

func run() error {
	multi := flag.Bool("m", false, "seleção múltipla no diretório atual (Tab para marcar)")
	flag.Parse()
	args := flag.Args()

	root := "."
	if len(args) > 0 {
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
		return runMulti(root)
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

// runMulti mantém o comportamento de lista recursiva com seleção múltipla.
func runMulti(root string) error {
	entries, err := listFiles(root)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("nenhum arquivo encontrado em %s", root)
	}

	opts := []fuzzyfinder.Option{
		fuzzyfinder.WithPreviewWindow(func(i, w, h int) string {
			return entries[i].Preview(root)
		}),
	}

	idxs, err := fuzzyfinder.FindMulti(
		entries,
		func(i int) string { return entries[i].Label },
		opts...,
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

func listFiles(root string) ([]fileEntry, error) {
	var entries []fileEntry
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
		// opcional: pular diretórios ocultos como .git
		// if strings.HasPrefix(base, ".") { return nil }

		rel, _ := filepath.Rel(root, path)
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
	if err != nil {
		return nil, fmt.Errorf("listar arquivos: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		// diretórios primeiro, depois por nome
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return entries[i].Label < entries[j].Label
	})
	return entries, nil
}

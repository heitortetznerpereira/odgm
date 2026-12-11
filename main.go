package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

type ModuleEntry struct {
	globals starlark.StringDict
	err     error
}

type ScriptLoader struct {
	baseDir  string
	cache    map[string]*ModuleEntry
	builtins starlark.StringDict
}

func NewScriptLoader(baseDir string, builtins starlark.StringDict) *ScriptLoader {
	return &ScriptLoader{
		baseDir:  baseDir,
		cache:    make(map[string]*ModuleEntry),
		builtins: builtins,
	}
}

func (l *ScriptLoader) Load(thread *starlark.Thread, module string) (starlark.StringDict, error) {
	entry, ok := l.cache[module]
	if entry != nil {
		return entry.globals, entry.err
	}
	if ok {
		return nil, fmt.Errorf("ciclo de importação detectado ao carregar %q", module)
	}
	l.cache[module] = nil
	fullPath := filepath.Join(l.baseDir, filepath.Clean(module))
	globals, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, fullPath, nil, l.builtins)
	l.cache[module] = &ModuleEntry{globals: globals, err: err}
	return globals, err
}

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "Hello, World!")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	loader := NewScriptLoader("./", nil)
	thread := &starlark.Thread{Name: "my thread", Load: loader.Load}
	_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "hi.star", nil, nil)
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}

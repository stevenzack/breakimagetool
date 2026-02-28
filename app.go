package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/stevenzack/openurl"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) HandleFiles(files ...string) error {
	if len(files) == 0 {
		return nil
	}
	fmt.Println(files)
	for _, file := range files {
		fmt.Println(file)
		lstat, e := os.Lstat(file)
		if e != nil {
			log.Println(e)
			continue
		}
		if lstat.IsDir() {
			filepath.WalkDir(file, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				e := a.handleFile(path)
				if e != nil {
					log.Println(e)
					return nil
				}

				return nil
			})
			continue
		}
		e = a.handleFile(file)
		if e != nil {
			log.Println(e)
		}
	}

	openurl.Open(filepath.Dir(files[0]))
	return nil
}
func (a *App) handleFile(file string) error {
	lstat, e := os.Lstat(file)
	if e != nil {
		log.Println(e)
		return e
	}
	size := lstat.Size()
	fi, e := os.Open(file)
	if e != nil {
		log.Println(e)
		return e
	}
	defer fi.Close()

	ext := filepath.Ext(file)
	dst := strings.TrimSuffix(file, ext) + "-half" + ext
	fo, e := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if e != nil {
		log.Println(e)
		return e
	}
	defer fo.Close()

	buf := make([]byte, 10240)
	sum := 0
	for {
		n, e := fi.Read(buf)
		if e != nil {
			if e == io.EOF {
				break
			}
			log.Println(e)
			return e
		}
		_, e = fo.Write(buf[:n])
		if e != nil {
			log.Println(e)
			return e
		}

		sum += n
		if sum*2 > int(size) {
			return nil
		}
	}
	return nil
}
func (a *App) DoOpenFiles() {
	files, e := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{})
	if e != nil {
		log.Println(e)
		return
	}
	go a.HandleFiles(files...)
}
func (a *App) DoOpenDir() {
	dir, e := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{})
	if e != nil {
		log.Println(e)
		return
	}
	go a.HandleFiles(dir)
}

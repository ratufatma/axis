package cli


import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

func RunDev() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	projectRoot := "."

	err = filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() && !strings.Contains(path, ".git") {
			return watcher.Add(path)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	cmd := runApp()

	log.Println("Axis running in development mode...")

	for {
		select {
		case event := <-watcher.Events:
			if strings.HasSuffix(event.Name, ".go") {
				log.Println("Change detected:", event.Name)
				cmd.Process.Kill()
				cmd = runApp()
			}
		case err := <-watcher.Errors:
			log.Println("Watcher error:", err)
		}
	}
}

func runApp() *exec.Cmd {
	cmd := exec.Command("go", "run", "./cmd/axis")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		log.Fatal(err)
	}

	return cmd
}

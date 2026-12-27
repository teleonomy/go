// Command moduleproxy writes the committed SDK as one version of a Go module
// proxy, so that a consumer can resolve it before it is released. Its
// arguments are the repository, the version and the output directory. Use the
// output as GOPROXY=file://<directory>.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

const modulePath = "github.com/teleonomy/go"

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("usage: moduleproxy <repository> <version> <output directory>")
	}
	if err := write(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		log.Fatalf("moduleproxy: %v", err)
	}
}

func write(repository, version, output string) (err error) {
	// Check rejects a major version that the module path does not carry.
	if err := module.Check(modulePath, version); err != nil {
		return err
	}
	goMod, err := os.ReadFile(filepath.Join(repository, "go.mod"))
	if err != nil {
		return err
	}
	dir := filepath.Join(output, filepath.FromSlash(modulePath), "@v")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	info := fmt.Sprintf(`{"Version": %q, "Time": %q}`, version, time.Now().UTC().Format(time.RFC3339))
	for name, data := range map[string][]byte{"list": []byte(version + "\n"), version + ".info": []byte(info), version + ".mod": goMod} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	archive, err := os.Create(filepath.Join(dir, version+".zip"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, archive.Close()) }()
	return zip.CreateFromVCS(archive, module.Version{Path: modulePath, Version: version}, repository, "HEAD", "")
}

package main

import (
	"os"
	"strings"
	"testing"
)

const contract = "../../../openapi.yaml"

// A contract change that the generator does not understand must stop it. Each
// case edits the pinned document once.
func TestGenerateRejectsWhatItCannotMap(t *testing.T) {
	source, err := os.ReadFile(contract)
	if err != nil {
		t.Fatal(err)
	}
	const listVolumes = "operationId: teleonomy.compute.v1.VolumeService.ListVolumes"
	for _, c := range []struct{ name, old, new, want string }{
		{"new service", listVolumes, "operationId: teleonomy.compute.v1.BackupService.ListBackups", "choose a Client field for service Backup"},
		{"two operations with one name", listVolumes, "operationId: teleonomy.compute.v1.VolumeService.GetVolume", "duplicate"},
		{"unknown keyword", "    teleonomy.compute.v1.Volume:\n", "    teleonomy.compute.v1.Volume:\n      patternProperties: {}\n", "patternProperties"},
		{"unknown format", "format: int32", "format: uint32", `unsupported type "integer:uint32"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(string(source), c.old) {
				t.Fatalf("the contract no longer contains %q", c.old)
			}
			_, _, err := generate([]byte(strings.Replace(string(source), c.old, c.new, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want one about %q", err, c.want)
			}
		})
	}
	t.Run("schema name taken by another package", func(t *testing.T) {
		name := typeNames["teleonomy.identities.v1.Identity"]
		delete(typeNames, "teleonomy.identities.v1.Identity")
		defer func() { typeNames["teleonomy.identities.v1.Identity"] = name }()
		_, _, err := generate(source)
		if err == nil || !strings.Contains(err.Error(), "duplicate symbol Identity") {
			t.Errorf("error = %v, want a duplicate symbol", err)
		}
	})
}

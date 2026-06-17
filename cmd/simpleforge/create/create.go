package create

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const template = `-- Write migration SQL here.
`

var validName = regexp.MustCompile(`^[a-z0-9_]+$`)

func Migration(dir string, name string, noDown bool) error {
	name = normalize(name)
	if name == "" {
		return errors.New("migration name is required")
	}
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid migration name: %s", name)
	}

	version := time.Now().UTC().Format("20060102150405")

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	up := filepath.Join(dir, fmt.Sprintf("%s_%s.up.sql", version, name))
	if err := os.WriteFile(up, []byte(template), 0644); err != nil {
		return err
	}

	fmt.Println(up)

	if noDown {
		return nil
	}

	down := filepath.Join(dir, fmt.Sprintf("%s_%s.down.sql", version, name))
	if err := os.WriteFile(down, []byte(template), 0644); err != nil {
		return err
	}

	fmt.Println(down)

	return nil
}

func normalize(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")

	return name
}

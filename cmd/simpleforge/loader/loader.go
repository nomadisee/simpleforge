package loader

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

type Migration struct {
	Version string
	Name    string
	UpSQL   string
	DownSQL string
}

func Load(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	grouped := map[string]*Migration{}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		file := entry.Name()

		parsed, err := parse(file)
		if err != nil {
			return nil, err
		}

		if parsed == nil {
			continue
		}

		sql, err := fs.ReadFile(fsys, path.Join(dir, file))
		if err != nil {
			return nil, err
		}

		key := parsed.Version

		if _, exists := grouped[key]; !exists {
			grouped[key] = &Migration{
				Version: parsed.Version,
				Name:    parsed.Name,
			}
		}

		migration := grouped[key]

		if migration.Name != parsed.Name {
			return nil, fmt.Errorf(
				"duplicate version with differing names: %s",
				parsed.Version,
			)
		}

		switch parsed.Direction {
		case "up":
			if migration.UpSQL != "" {
				return nil, fmt.Errorf(
					"duplicate up migration: %s",
					file,
				)
			}

			migration.UpSQL = string(sql)

		case "down":
			if migration.DownSQL != "" {
				return nil, fmt.Errorf(
					"duplicate down migration: %s",
					file,
				)
			}

			migration.DownSQL = string(sql)
		}
	}

	migrations := make([]Migration, 0, len(grouped))

	for _, migration := range grouped {
		if migration.UpSQL == "" {
			return nil, fmt.Errorf(
				"missing up migration for version %s",
				migration.Version,
			)
		}

		migrations = append(migrations, *migration)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

type parsedFile struct {
	Version   string
	Name      string
	Direction string
}

func parse(file string) (*parsedFile, error) {
	if !strings.HasSuffix(file, ".sql") {
		return nil, nil
	}

	file = strings.TrimSuffix(file, ".sql")

	var direction string

	switch {
	case strings.HasSuffix(file, ".up"):
		direction = "up"
		file = strings.TrimSuffix(file, ".up")

	case strings.HasSuffix(file, ".down"):
		direction = "down"
		file = strings.TrimSuffix(file, ".down")

	default:
		return nil, fmt.Errorf(
			"invalid migration filename: %s",
			file,
		)
	}

	version, name, ok := strings.Cut(file, "_")
	if !ok {
		return nil, fmt.Errorf(
			"invalid migration filename: %s",
			file,
		)
	}

	if version == "" || name == "" {
		return nil, fmt.Errorf(
			"invalid migration filename: %s",
			file,
		)
	}

	return &parsedFile{
		Version:   version,
		Name:      name,
		Direction: direction,
	}, nil
}

package planner

import (
	"fmt"
	"simpleforge/cmd/simpleforge/loader"
)

type Plan struct {
	Migrations []loader.Migration
}

func Up(
	migrations []loader.Migration,
	applied map[string]bool,
	all bool,
	version string,
) (Plan, error) {
	if versionExists(version) {
		found := false

		for _, migration := range migrations {
			if migration.Version == version {
				found = true
				break
			}
		}

		if !found {
			return Plan{}, fmt.Errorf(
				"version does not exist: %s",
				version,
			)
		}
	}

	var planned []loader.Migration

	for _, migration := range migrations {
		if applied[migration.Version] {
			continue
		}

		planned = append(planned, migration)

		if versionExists(version) && migration.Version == version {
			break
		}

		if !all && !versionExists(version) {
			break
		}
	}

	return Plan{
		Migrations: planned,
	}, nil
}

func Down(
	migrations []loader.Migration,
	applied map[string]bool,
	version string,
) (Plan, error) {
	if version != "" {
		found := false

		for _, migration := range migrations {
			if migration.Version == version {
				found = true
				break
			}
		}

		if !found {
			return Plan{}, fmt.Errorf(
				"version does not exist: %s",
				version,
			)
		}
	}

	appliedMigrations := make([]loader.Migration, 0)

	for i := len(migrations) - 1; i >= 0; i-- {
		migration := migrations[i]

		if applied[migration.Version] {
			appliedMigrations = append(
				appliedMigrations,
				migration,
			)
		}
	}

	if version == "" {
		if len(appliedMigrations) == 0 {
			return Plan{}, nil
		}

		migration := appliedMigrations[0]

		if migration.DownSQL == "" {
			return Plan{}, fmt.Errorf(
				"latest migration has no down migration: %s",
				migration.Version,
			)
		}

		return Plan{
			Migrations: []loader.Migration{
				migration,
			},
		}, nil
	}

	planned := make([]loader.Migration, 0)

	for _, migration := range appliedMigrations {
		if migration.DownSQL == "" {
			return Plan{}, fmt.Errorf(
				"migration has no down migration: %s",
				migration.Version,
			)
		}

		planned = append(planned, migration)

		if migration.Version == version {
			break
		}
	}

	return Plan{
		Migrations: planned,
	}, nil
}

func versionExists(version string) bool {
	return version != ""
}

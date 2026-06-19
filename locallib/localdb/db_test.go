package localdb

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTenantSchemaContextHelpers(t *testing.T) {
	ctx := context.Background()
	if got := GetTenantSchema(ctx); got != "" {
		t.Fatalf("GetTenantSchema(empty) = %q, want empty", got)
	}
	if schema, ok := TenantSchemaFromContext(ctx); ok || schema != "" {
		t.Fatalf("TenantSchemaFromContext(empty) = (%q,%v), want empty false", schema, ok)
	}

	ctx = WithTenantSchema(ctx, "simpleforge")
	if got := GetTenantSchema(ctx); got != "simpleforge" {
		t.Fatalf("GetTenantSchema() = %q, want simpleforge", got)
	}
	if schema, ok := TenantSchemaFromContext(ctx); !ok || schema != "simpleforge" {
		t.Fatalf("TenantSchemaFromContext() = (%q,%v), want simpleforge true", schema, ok)
	}
}

func TestTenantSchemaFromContextTreatsEmptySchemaAsMissing(t *testing.T) {
	ctx := WithTenantSchema(context.Background(), "")
	if schema, ok := TenantSchemaFromContext(ctx); ok || schema != "" {
		t.Fatalf("TenantSchemaFromContext(empty schema) = (%q,%v), want empty false", schema, ok)
	}
}

func TestQualifySQLRequiresTenantSchema(t *testing.T) {
	_, err := qualifySQL(context.Background(), `SELECT * FROM {{player}}`)
	if !errors.Is(err, ErrMissingTenantSchema) {
		t.Fatalf("qualifySQL() error = %v, want %v", err, ErrMissingTenantSchema)
	}
}

func TestQualifySQLReplacesTenantTableTokensWithQuotedSchemaQualifiedIdentifiers(t *testing.T) {
	ctx := WithTenantSchema(context.Background(), `game_01`)

	got, err := qualifySQL(ctx, `SELECT * FROM {{player}} p JOIN {{stat_event}} e ON e.player_id = p.id`)
	if err != nil {
		t.Fatalf("qualifySQL() error = %v", err)
	}

	wantParts := []string{`"game_01"."player"`, `"game_01"."stat_event"`}
	for _, want := range wantParts {
		if !strings.Contains(got, want) {
			t.Fatalf("qualified SQL %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, "{{") || strings.Contains(got, "}}") {
		t.Fatalf("qualified SQL still contains tenant token: %q", got)
	}
}

func TestQualifySQLEscapesTenantSchema(t *testing.T) {
	ctx := WithTenantSchema(context.Background(), `tenant"quoted`)

	got, err := qualifySQL(ctx, `SELECT * FROM {{player}}`)
	if err != nil {
		t.Fatalf("qualifySQL() error = %v", err)
	}

	if !strings.Contains(got, `"tenant""quoted"."player"`) {
		t.Fatalf("qualified SQL did not escape schema safely: %q", got)
	}
}

func TestQualifySQLRejectsMalformedTenantTokens(t *testing.T) {
	ctx := WithTenantSchema(context.Background(), "simpleforge")

	_, err := qualifySQL(ctx, `SELECT * FROM {{bad-name}}`)
	if !errors.Is(err, ErrInvalidTenantToken) {
		t.Fatalf("qualifySQL() error = %v, want %v", err, ErrInvalidTenantToken)
	}
}

func TestQualifyBatchQualifiesAllItemsAndPreservesArgs(t *testing.T) {
	ctx := WithTenantSchema(context.Background(), "simpleforge")
	items := []batchItem{
		{sql: `INSERT INTO {{player}} (name) VALUES ($1)`, args: []any{"Ada"}},
		{sql: `UPDATE {{stat}} SET name = $1`, args: []any{"kills"}},
	}

	got, err := qualifyBatch(ctx, items)
	if err != nil {
		t.Fatalf("qualifyBatch() error = %v", err)
	}
	if len(got) != len(items) {
		t.Fatalf("qualified len = %d, want %d", len(got), len(items))
	}
	if got[0].args[0] != "Ada" || got[1].args[0] != "kills" {
		t.Fatalf("qualified batch args changed: %#v", got)
	}
	if !strings.Contains(got[0].sql, `"simpleforge"."player"`) || !strings.Contains(got[1].sql, `"simpleforge"."stat"`) {
		t.Fatalf("qualified batch did not qualify SQL: %#v", got)
	}
}

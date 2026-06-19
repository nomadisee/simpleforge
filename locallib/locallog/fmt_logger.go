package locallog

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"simpleforge/locallib/localctx"
	"sort"
	"strings"
)

type FmtLogger struct {
	pretty bool
	levels map[slog.Level]struct{}
	attrs  []slog.Attr
	groups []string
}

func NewFmtLogger(pretty bool, levels map[slog.Level]struct{}) *FmtLogger {
	return &FmtLogger{
		pretty: pretty,
		levels: levels,
	}
}

func (h *FmtLogger) Levels() map[slog.Level]struct{} {
	return h.levels
}

func (h *FmtLogger) Logger() *slog.Logger {
	return slog.New(h)
}

func (h *FmtLogger) EnabledForContext(ctx context.Context, levels map[slog.Level]struct{}) context.Context {
	next := *h
	next.levels = levels

	return context.WithValue(ctx, localctx.LoggerKey{}, &next)
}

func (h *FmtLogger) Enabled(ctx context.Context, level slog.Level) bool {
	_, ok := h.levels[level]
	return ok
}

func (h *FmtLogger) Handle(ctx context.Context, record slog.Record) error {
	fields := map[string]any{
		"log_time": record.Time.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
		"level":    strings.ToLower(record.Level.String()),
		"message":  record.Message,
	}

	for _, attr := range h.attrs {
		h.addAttr(fields, h.groups, attr)
	}

	record.Attrs(func(attr slog.Attr) bool {
		h.addAttr(fields, h.groups, attr)
		return true
	})

	if h.pretty {
		return writePrettyYaml(os.Stdout, fields)
	}

	return json.NewEncoder(os.Stdout).Encode(fields)
}

func (h *FmtLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(cloneAttrs(h.attrs), attrs...)

	return &next
}

func (h *FmtLogger) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	next := *h
	next.groups = append(cloneStrings(h.groups), name)

	return &next
}

func (h *FmtLogger) addAttr(fields map[string]any, groups []string, attr slog.Attr) {
	if attr.Key == "" {
		return
	}

	attr.Value = attr.Value.Resolve()

	if attr.Value.Kind() == slog.KindGroup {
		nextGroups := append(cloneStrings(groups), attr.Key)
		for _, groupAttr := range attr.Value.Group() {
			h.addAttr(fields, nextGroups, groupAttr)
		}
		return
	}

	fields[joinKey(groups, attr.Key)] = attrValue(attr.Value)
}

func attrValue(value slog.Value) any {
	value = value.Resolve()

	switch value.Kind() {
	case slog.KindBool:
		return value.Bool()
	case slog.KindDuration:
		return value.Duration().String()
	case slog.KindFloat64:
		return value.Float64()
	case slog.KindInt64:
		return value.Int64()
	case slog.KindString:
		return value.String()
	case slog.KindTime:
		return value.Time().UTC().Format("2006-01-02T15:04:05.999999999Z07:00")
	case slog.KindUint64:
		return value.Uint64()
	case slog.KindGroup:
		group := map[string]any{}
		for _, attr := range value.Group() {
			if attr.Key == "" {
				continue
			}
			group[attr.Key] = attrValue(attr.Value)
		}
		return group
	case slog.KindAny:
		if err, ok := value.Any().(error); ok {
			return err.Error()
		}
		return value.Any()
	default:
		return value.Any()
	}
}

func joinKey(groups []string, key string) string {
	if len(groups) == 0 {
		return key
	}

	parts := append(cloneStrings(groups), key)
	return strings.Join(parts, ".")
}

func writePrettyYaml(file *os.File, fields map[string]any) error {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if _, err := fmt.Fprintf(file, "%s: %s\n", key, yamlScalar(fields[key])); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintln(file)
	return err
}

func yamlScalar(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprintf("%d", v)
	case int8:
		return fmt.Sprintf("%d", v)
	case int16:
		return fmt.Sprintf("%d", v)
	case int32:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	case uint:
		return fmt.Sprintf("%d", v)
	case uint8:
		return fmt.Sprintf("%d", v)
	case uint16:
		return fmt.Sprintf("%d", v)
	case uint32:
		return fmt.Sprintf("%d", v)
	case uint64:
		return fmt.Sprintf("%d", v)
	case float32:
		return fmt.Sprintf("%v", v)
	case float64:
		return fmt.Sprintf("%v", v)
	case string:
		encoded, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%q", v)
		}
		return string(encoded)
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%q", fmt.Sprint(v))
		}
		return string(encoded)
	}
}

func cloneAttrs(attrs []slog.Attr) []slog.Attr {
	if len(attrs) == 0 {
		return nil
	}

	cloned := make([]slog.Attr, len(attrs))
	copy(cloned, attrs)

	return cloned
}

func cloneStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	cloned := make([]string, len(values))
	copy(cloned, values)

	return cloned
}

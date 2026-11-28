package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
)

type insertField struct {
	key, kind, label, value string
	choices                 []string
}

type placeholder struct {
	kind, label, option, locale string
}

var placeholders = regexp.MustCompile(`\\?\{\{([^}]+)\}\}`)

func parsePlaceholder(s string) placeholder {
	var p placeholder
	kind, opts, hasOpts := strings.Cut(s, ":")
	p.kind = strings.ToLower(kind)
	switch strings.SplitN(p.kind, "@", 2)[0] {
	case "date", "time", "datetime", "weekday", "month", "year":
		if i := strings.LastIndexByte(s, '@'); i >= 0 {
			p.locale = s[i+1:]
			s = s[:i]
			kind, opts, _ = strings.Cut(s, ":")
			p.kind = strings.ToLower(kind)
		}
		p.option = opts
	case "select":
		var ok bool
		p.label, p.option, ok = strings.Cut(opts, "=")
		if !ok {
			p.label, p.option = "", opts
		}
	case "input", "textarea":
		p.label, p.option, _ = strings.Cut(opts, "=")
	default:
		if hasOpts && p.kind != "phrase" {
			p.kind, p.label = "input", s
		}
	}
	return p
}

func (p placeholder) prompt() bool {
	return p.kind == "input" || p.kind == "textarea" || p.kind == "select"
}

func (p placeholder) fieldKey(i int) string {
	if p.label != "" {
		return p.label
	}
	return "__" + p.kind + "_" + strconv.Itoa(i)
}

func insertFields(s string) []insertField {
	var fields []insertField
	seen := map[string]bool{}
	for i, m := range placeholders.FindAllStringSubmatch(s, -1) {
		if strings.HasPrefix(m[0], `\`) {
			continue
		}
		p := parsePlaceholder(m[1])
		key := p.fieldKey(i)
		if !p.prompt() || seen[key] {
			continue
		}
		seen[key] = true
		f := insertField{key: key, kind: p.kind, label: p.label, value: p.option}
		if p.kind == "select" {
			hasDefault := false
			for _, raw := range strings.Split(p.option, ",") {
				raw = strings.TrimSpace(raw)
				choice, preferred := strings.CutPrefix(raw, "*")
				if len(f.choices) == 0 || preferred && !hasDefault {
					f.value = choice
				}
				hasDefault = hasDefault || preferred
				f.choices = append(f.choices, choice)
			}
		}
		fields = append(fields, f)
	}
	return fields
}

func expandPhrase(s, clipboard, locale string, now time.Time, fields []insertField) string {
	values := make(map[string]string, len(fields))
	for _, f := range fields {
		values[f.key] = f.value
	}
	i := -1
	return placeholders.ReplaceAllStringFunc(s, func(raw string) string {
		i++
		if literal, ok := strings.CutPrefix(raw, `\`); ok {
			return literal
		}
		p := parsePlaceholder(raw[2 : len(raw)-2])
		if value, ok := values[p.fieldKey(i)]; p.prompt() && ok {
			return value
		}
		formatLocale := locale
		if p.locale != "" {
			formatLocale = p.locale
		}
		switch p.kind {
		case "clipboard":
			return clipboard
		case "date", "datetime", "time", "weekday", "month", "year":
			return placeholderTime(p, now, formatLocale)
		default:
			return raw
		}
	})
}

func placeholderTime(p placeholder, t time.Time, locale string) string {
	format := p.option
	if p.kind == "date" || p.kind == "datetime" {
		if offset, rest, ok := strings.Cut(format, "|"); ok {
			days, _ := strconv.Atoi(strings.TrimSpace(offset))
			t, format = t.AddDate(0, 0, days), strings.TrimSpace(rest)
		} else if days, err := strconv.Atoi(format); err == nil {
			t, format = t.AddDate(0, 0, days), ""
		}
	}
	local := func(pattern string) string {
		return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: pattern})
	}
	switch p.kind {
	case "weekday":
		return local("EEEE")
	case "month":
		return local("LLLL")
	case "year":
		return t.Format("2006")
	case "time":
		if format == "12h" {
			return local("hm")
		}
		if strings.Contains(format, ":") {
			return strings.NewReplacer("HH", t.Format("15"), "H", strconv.Itoa(t.Hour()),
				"hh", t.Format("03"), "h", t.Format("3"), "mm", t.Format("04"),
				"m", t.Format("4"), "ss", t.Format("05"), "s", t.Format("5"),
				"A", t.Format("PM"), "a", t.Format("pm")).Replace(format)
		}
		return local("Hm")
	case "datetime":
		switch format {
		case "short":
			return local("yMdjm")
		case "long":
			return local("yMMMMdjm")
		default:
			return t.Format("2006-01-02") + " " + local("Hm")
		}
	default:
		switch format {
		case "short":
			return local("yMd")
		case "long":
			return local("yMMMMd")
		case "":
			if p.locale != "" {
				return local("yMd")
			}
			return t.Format("2006-01-02")
		default:
			return strings.NewReplacer("YYYY", t.Format("2006"), "YY", t.Format("06"),
				"MMMM", local("LLLL"), "MMM", local("LLL"), "MM", t.Format("01"), "M", t.Format("1"),
				"DD", t.Format("02"), "D", t.Format("2"), "dddd", local("EEEE"), "ddd", local("EEE")).Replace(format)
		}
	}
}

func resolveReferences(s string, lookup func(string) (string, bool), root string) string {
	active := map[string]bool{strings.ToLower(root): true}
	var resolve func(string, int) string
	resolve = func(text string, depth int) string {
		if depth == 0 {
			return text
		}
		return placeholders.ReplaceAllStringFunc(text, func(raw string) string {
			m := phraseReference.FindStringSubmatch(raw)
			if len(m) == 0 || m[0] != raw {
				return raw
			}
			id := strings.ToLower(m[1])
			if active[id] {
				return raw
			}
			content, ok := lookup(id)
			if !ok {
				return raw
			}
			active[id] = true
			content = resolve(content, depth-1)
			delete(active, id)
			return content
		})
	}
	return resolve(s, 10)
}

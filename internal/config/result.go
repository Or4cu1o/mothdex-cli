package config

import (
	"maps"
	"slices"
)

func cloneValue(v any) any {
	if values, ok := v.([]string); ok {
		return slices.Clone(values)
	}
	return v
}

func cloneValues(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = cloneValue(value)
	}
	return out
}

// Clone returns independent maps, slices and typed values.
func (r Result) Clone() Result {
	st := &state{vals: cloneValues(r.vals), src: maps.Clone(r.src)}
	out := st.result(r.Warnings)
	if r.file != nil {
		file := r.file.Clone()
		out.file = &file
	}
	return out
}

// FileLayer returns defaults plus the validated file, without environment or flag overrides.
func (r Result) FileLayer() Result {
	if r.file != nil {
		return r.file.Clone()
	}
	return newState().result(nil)
}

// MergeKeys replaces selected keys with already validated values from desired.
// Both inputs remain unchanged; dynamic keys removed from desired return to their default.
func (r Result) MergeKeys(desired Result, keys []string) Result {
	st := &state{vals: cloneValues(r.vals), src: maps.Clone(r.src)}
	for _, key := range keys {
		spec, ok := lookup(key)
		if !ok {
			continue
		}
		value, present := desired.vals[key]
		source := desired.src[key]
		if !present {
			value, source = spec.defaultValue(), SourceDefault
		}
		st.vals[key], st.src[key] = cloneValue(value), source
	}
	return st.result(desired.Warnings)
}

// StartupSelections preserves the existing permissive --lang and --profile
// selectors. Their resolvers accept inputs beyond the persisted config schema.
// Only explicitly supplied, nonempty selectors are projected, with raw values.
type StartupSelections struct {
	Language, Profile string
}

// WithStartupSelections projects only these two flag equivalents, after Load
// has validated the entire file, environment and ordinary flags. It does not
// change schema validation or resolve a locale or profile.
func (r Result) WithStartupSelections(selected StartupSelections) Result {
	st := &state{vals: cloneValues(r.vals), src: maps.Clone(r.src)}
	for key, value := range map[string]string{"interface.language": selected.Language, "profile.id": selected.Profile} {
		if value != "" {
			st.vals[key], st.src[key] = value, SourceFlag
		}
	}
	out := st.result(r.Warnings)
	if r.file != nil {
		file := r.file.Clone()
		out.file = &file
	}
	return out
}

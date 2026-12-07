package pawnlint

import (
	"encoding/json"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

// Severity is a stable serialized finding level. Off disables a rule; it is
// never emitted as a finding severity.
type Severity string

const (
	Off     Severity = "off"
	Info    Severity = "info"
	Warning Severity = "warning"
	Error   Severity = "error"
)

func (s Severity) valid() bool {
	return s == Off || s == Info || s == Warning || s == Error
}

// Config has project-wide settings followed by path overrides in listed
// order. The last matching override wins separately for each rule.
type Config struct {
	Rules      map[RuleID]Severity `json:"rules,omitempty"`
	Overrides  []Override          `json:"overrides,omitempty"`
	Complexity ComplexityOptions   `json:"complexity,omitzero"`
}

type Override struct {
	Files string              `json:"files"`
	Rules map[RuleID]Severity `json:"rules"`
}

// DecodeConfig reads one JSON object. Rule IDs and override patterns are
// validated against the rule registry by New.
func DecodeConfig(r io.Reader) (Config, error) {
	dec := json.NewDecoder(r)
	if tok, err := dec.Token(); err != nil {
		return Config{}, fmt.Errorf("pawnlint config: %w", err)
	} else if tok != json.Delim('{') {
		return Config{}, fmt.Errorf("pawnlint config: expected an object")
	}
	c := Config{}
	err := readObject(dec, func(key string) error {
		switch key {
		case "rules":
			var err error
			c.Rules, err = readRules(dec)
			return err
		case "overrides":
			var err error
			c.Overrides, err = readOverrides(dec)
			return err
		case "complexity":
			var err error
			c.Complexity, err = readComplexity(dec)
			return err
		default:
			return fmt.Errorf("unknown field %q", key)
		}
	})
	if err == nil {
		if _, tail := dec.Token(); tail != io.EOF {
			err = fmt.Errorf("expected end of input after config object")
		}
	}
	if err != nil {
		return Config{}, fmt.Errorf("pawnlint config: %w", err)
	}
	return c, nil
}

func readObject(dec *json.Decoder, field func(string) error) error {
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return fmt.Errorf("expected an object key")
		}
		if seen[key] {
			return fmt.Errorf("duplicate field %q", key)
		}
		seen[key] = true
		if err := field(key); err != nil {
			return err
		}
	}
	return consume(dec, '}')
}

func consume(dec *json.Decoder, want json.Delim) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != want {
		return fmt.Errorf("expected %q", want)
	}
	return nil
}

func readRules(dec *json.Decoder) (map[RuleID]Severity, error) {
	if err := consume(dec, '{'); err != nil {
		return nil, err
	}
	rules := map[RuleID]Severity{}
	err := readObject(dec, func(key string) error {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		value, ok := token.(string)
		if !ok {
			return fmt.Errorf("severity for %q must be a string", key)
		}
		rules[RuleID(key)] = Severity(value)
		return nil
	})
	return rules, err
}

func readComplexity(dec *json.Decoder) (ComplexityOptions, error) {
	opts := ComplexityOptions{}
	if err := consume(dec, '{'); err != nil {
		return opts, fmt.Errorf("complexity: %w", err)
	}
	err := readObject(dec, func(key string) error {
		switch key {
		case "max":
			if err := dec.Decode(&opts.Max); err != nil || opts.Max == nil {
				return fmt.Errorf("complexity.max must be a nonnegative integer")
			}
		case "variant":
			value, err := dec.Token()
			variant, ok := value.(string)
			if err != nil || !ok || variant == "" {
				return fmt.Errorf("complexity.variant must be classic or modified")
			}
			opts.Variant = ComplexityVariant(variant)
		default:
			return fmt.Errorf("unknown complexity field %q", key)
		}
		return nil
	})
	if err == nil {
		_, err = opts.resolve()
	}
	return opts, err
}

func readOverrides(dec *json.Decoder) ([]Override, error) {
	if err := consume(dec, '['); err != nil {
		return nil, err
	}
	var result []Override
	for dec.More() {
		if err := consume(dec, '{'); err != nil {
			return nil, err
		}
		override := Override{}
		err := readObject(dec, func(key string) error {
			switch key {
			case "files":
				token, err := dec.Token()
				if err != nil {
					return err
				}
				var ok bool
				override.Files, ok = token.(string)
				if !ok {
					return fmt.Errorf("override files must be a string")
				}
				return nil
			case "rules":
				var err error
				override.Rules, err = readRules(dec)
				return err
			default:
				return fmt.Errorf("unknown override field %q", key)
			}
		})
		if err != nil {
			return nil, fmt.Errorf("override %d: %w", len(result)+1, err)
		}
		result = append(result, override)
	}
	return result, consume(dec, ']')
}

func checkedPath(s string, glob bool) ([]string, error) {
	if s == "" || strings.ContainsAny(s, "\\:\x00\r\n") || s != path.Clean(s) {
		return nil, fmt.Errorf("%q must be a clean project-relative slash path", s)
	}
	parts := strings.Split(s, "/")
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return nil, fmt.Errorf("%q must be a clean project-relative slash path", s)
		}
		if glob && p != "**" {
			if strings.Contains(p, "**") {
				return nil, fmt.Errorf("%q: ** must be an entire path segment", s)
			}
			if _, err := path.Match(p, ""); err != nil {
				return nil, fmt.Errorf("%q: %w", s, err)
			}
		}
	}
	return parts, nil
}

func matches(glob, parts []string) bool {
	// dp[i] records whether the pattern so far matches parts[:i]. ** extends
	// that match across any number of segments, including zero.
	dp := make([]bool, len(parts)+1)
	dp[0] = true
	for _, p := range glob {
		if p == "**" {
			for i := 1; i < len(dp); i++ {
				dp[i] = dp[i] || dp[i-1]
			}
		} else {
			for i := len(parts); i > 0; i-- {
				ok, _ := path.Match(p, parts[i-1])
				dp[i] = dp[i-1] && ok
			}
			dp[0] = false
		}
	}
	return dp[len(parts)]
}

func sortedIDs[V any](m map[RuleID]V) []RuleID {
	ids := make([]RuleID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
